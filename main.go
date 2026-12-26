package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"
)

// 这些常量来自 macOS 的系统头文件，这里手动定义
const (
	// 对应 SYSPROTO_CONTROL：用于和内核控制器（kernel control）通信的协议号
	SystemProtoControl = 2
	// 对应 UTUN_OPT_IFNAME：查询网卡名称的 socket 选项
	uTunOptIFName = 2
	// utun 内核控制器的名字，内核靠它找到 utun 模块
	uTunControl = "com.apple.net.utun_control"
)

// initUTun 创建一张 utun 虚拟网卡，并持续读取经过它的数据包。
//
// 整体流程：创建 socket -> 用名字查控制器 ID -> connect 创建网卡 -> 查网卡名 -> 监听
//
// 网卡的生命周期和 fd 绑定：fd 一关闭，网卡就会被内核销毁。
// 所以正常情况下这个函数会一直阻塞在 monitor 里，不会返回。
func initUTun() error {
	// 1. 创建系统 socket
	// AF_SYSTEM 表示通信对象是内核，而不是网络上的其他主机
	// SOCK_DGRAM 保留消息边界，之后每次 Read 得到一个完整的数据包
	fd, err := unix.Socket(unix.AF_SYSTEM, unix.SOCK_DGRAM, SystemProtoControl)
	if err != nil {
		panic("初始化socket失败" + err.Error())
	}
	// 函数返回时关闭 fd，网卡也随之销毁
	defer unix.Close(fd)
	fmt.Println("pid:", os.Getpid())
	fmt.Println("fd:", fd)

	// 2. 获取控制器 ID
	// 控制器的 ID 由内核动态分配，不能写死，需要用名字去查
	info := &unix.CtlInfo{}
	// info.Name 是定长字节数组，不能直接用字符串赋值，所以用 copy
	copy(info.Name[:], uTunControl)
	// 传入 Name，内核会把查到的 ID 填到 info.Id
	if err := unix.IoctlCtlInfo(fd, info); err != nil {
		slog.Error("ioctl: " + err.Error())
		os.Exit(0)
	}
	fmt.Println("Control ID:", info.Id)

	// 3. 连接内核控制器，网卡就是在 connect 成功时创建的（需要 root 权限）
	addr := &unix.SockaddrCtl{
		ID: info.Id,
		// 0 表示由内核自动分配编号；填 N 则指定创建 utun(N-1)，例如 12 对应 utun11
		Unit: 0,
	}
	if err := unix.Connect(fd, addr); err != nil {
		fmt.Printf("connect: %s\n", err)
		os.Exit(0)
	}

	// 4. 编号是自动分配的，所以要反过来问内核：这张网卡叫什么名字
	name, err := unix.GetsockoptString(
		fd,
		SystemProtoControl,
		uTunOptIFName,
	)
	if err != nil {
		fmt.Printf("get sockopt: %s\n", err)
		os.Exit(0)
	}
	fmt.Println("Interface:", name)

	// 5. 循环读取数据包，只有出错时才会返回
	return monitor(fd)
}

func main() {
	// fmt.Println(runtime.GOMAXPROCS(0)) // 18
	// 收到 Ctrl+C（os.Interrupt）或 kill（SIGTERM）时，ctx 会被取消
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// initUTun 会一直阻塞，放到协程里运行，主协程才能等待退出信号
	go func() {
		if err := initUTun(); err != nil {
			fmt.Println("utun 异常退出:", err)
			// 主动取消 ctx，让下面的 <-ctx.Done() 返回，程序随之退出
			stop()
		}
	}()

	// 阻塞在这里，直到收到退出信号或 stop() 被调用
	<-ctx.Done()
	// main 返回后进程结束，系统会关闭进程的所有 fd，网卡随之销毁
	fmt.Println("虚拟网卡已销毁，程序退出...")
}
