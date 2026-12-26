package main

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

// monitor 使用 kqueue 监听 utun，有数据包时读取并打印。
//
// kqueue 是 macOS/BSD 的事件通知机制，作用类似 Linux 的 epoll：
// 先登记关心哪些 fd，然后休眠等待，有事件时由内核唤醒，不需要反复轮询。
func monitor(fd int) error {
	// 设置 uTun 为非堵塞模式：没有数据时 Read 立刻返回 EAGAIN，而不是卡住
	if err := unix.SetNonblock(fd, true); err != nil {
		return err
	}
	// 创建 kqueue，返回的 kq 本身也是一个 fd，用完需要关闭
	kq, err := unix.Kqueue()
	if err != nil {
		return err
	}
	defer unix.Close(kq)

	// 描述要监听的事件
	changes := []unix.Kevent_t{
		{
			Ident:  uint64(fd),       // 监听哪个 fd
			Filter: unix.EVFILT_READ, // 关心"可读"事件
			Flags:  unix.EV_ADD,      // 动作是添加；漏掉它会注册失败
		},
	}
	// 第 2 个参数是要登记的事件，第 3 个参数用来接收已触发的事件
	// 这里第 3 个参数为 nil，表示只登记、不等待
	_, err = unix.Kevent(kq, changes, nil, nil)
	if err != nil {
		return err
	}

	// 一次最多接收 16 个事件
	events := make([]unix.Kevent_t, 16)
	// 65535 是 IPv4 包的最大长度，另外 4 字节是 utun 在包前面加的协议族头
	buf := make([]byte, 65535+4)
	for {
		// 等待事件，最后一个参数是超时时间，nil 表示一直等
		// 返回值 n 是本次触发的事件数量
		n, err := unix.Kevent(kq, nil, events, nil)
		// EINTR 表示等待时被系统信号打断，不是真正的错误，重试即可
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return err
		}
		// 只有前 n 个元素是本次的有效事件
		for _, event := range events[:n] {
			// 事件带有错误标志时，错误码存放在 Data 里
			if event.Flags&unix.EV_ERROR != 0 {
				return unix.Errno(event.Data)
			}
			if event.Filter != unix.EVFILT_READ {
				continue
			}
			// 每次 Read 读出一个数据包。如果还有剩余的包没读，
			// 下一次 Kevent 会立刻再次通知（默认是水平触发），所以不会漏
			size, err := unix.Read(fd, buf)
			// EAGAIN：暂时没有数据；EINTR：被信号打断。都回去继续等
			if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EINTR) {
				continue
			}
			if err != nil {
				return err
			}
			// 读到 0 字节，说明对端（内核）已关闭
			if size == 0 {
				return fmt.Errorf("utun closed")
			}
			fmt.Printf(
				"FD=%d, Length=%d\n",
				event.Ident,
				size,
			)
			// 以十六进制打印，数据布局：
			//   buf[0:4]  协议族，00 00 00 02 是 IPv4，00 00 00 1E 是 IPv6
			//   buf[4:]   完整的 IP 包，IPv4 通常以 45 开头（版本 4，头部 20 字节）
			fmt.Printf("% X\n\n", buf[:size])
			// printHex(buf[:size])
		}
	}
}
