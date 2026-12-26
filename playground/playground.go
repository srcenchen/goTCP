package main

import (
	"encoding/binary"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

type SliceHeader struct {
	Data *byte
	Len  int
	Cap  int
}

func main() {
	//// 大端字节转十进制
	//data := []byte{0x1F, 0x90}
	//port := binary.BigEndian.Uint16(data)
	//fmt.Println(port)
	//// 大端十进制转字节
	//port = 8080
	//var d2 [2]byte
	//binary.BigEndian.PutUint16(d2[:], port)
	//fmt.Println(d2)
	//fmt.Println(ReadUint16(data))
	//sliceFeature()
	analysisIPv4()
}

// ReadUint16 手动实现 BigEndian 大端的Uint16
func ReadUint16(b []byte) uint16 {
	return uint16(b[0])<<8 | uint16(b[1])
}

// 切片的底层数据共享
func shared() {
	buf := []byte{1, 2, 3, 4}
	part := buf[:2]
	part[0] = 99
	fmt.Print(buf)

	// 共享切片带来的隐患
	fd, _ := os.Open("tools.go")
	buf = make([]byte, 65539)
	for {
		n, err := unix.Read(int(fd.Fd()), buf)
		if err != nil {
			return
		}
		go func([]byte) {

		}(buf[:n])
	}
}

func sliceFeature() {
	buf := make([]byte, 1024)
	header := buf[:20:20] // 对应的是 slice[low:high:max]
	fmt.Print(len(header), cap(header))
}

func analysisIPv4() {
	packet := []byte{
		// IPv4 header (20 bytes)
		0x45, 0x00, 0x00, 0x1c, 0x12, 0x34, 0x40, 0x00,
		0x40, 0x01, 0x14, 0x11, 0x0a, 0x4d, 0x00, 0x01,
		0x0a, 0x4d, 0x00, 0x02,
		// ICMP echo request (8 bytes)
		0x08, 0x00, 0xf7, 0xfd, 0x00, 0x01, 0x00, 0x01,
	}
	// 第一个字节
	// 版本 高四位
	version := packet[0] >> 4
	// IHL（Internet Header Length，IPv4 首部长度）是 IPv4 报头第 0 字节的低 4 位（占 4 bits）
	// 用来表示整个 IPv4 首部占多少个 32 位字（4 字节）。
	ihl := packet[0] & 0x0F
	headerLength := packet[ihl*4]
	_ = packet[headerLength:] // payload 模块
	// 第二个字节
	// DSCP 高6位 流量分类与差异化服务
	dscp := packet[1] >> 2
	// ECN 低2位
	ecn := packet[1] & 0x03
	// 第三、四字节
	// Total Length 总长度 占用16bit
	totalLength := binary.BigEndian.Uint16(packet[2:4])
	// 第四、五字节
	// Identification 占用16bit，主要用于分片重组
	id := binary.BigEndian.Uint16(packet[4:6])
	// 第六、七字节
	field := binary.BigEndian.Uint16(packet[6:8])
	// Flags 标志位 占用3bit
	// 最高位 Reserved 保留无含义
	// 中间位 DF 禁止分片标志
	flags := field >> 13
	df := flags&0x02 != 0
	// 最低位 MF 后续还有分片标识
	mf := flags&0x01 != 0
	// 低 13 位 Fragment Offset 分片偏移量
	offset := field & 0x1FFF
	offsetBytes := int(offset) * 8
	// 第八字节
	// ttl 每一跳路由都会减少一个ttl
	ttl := packet[8]
	// 第九字节
	// 协议
	protocol := packet[9]
	// 第10、11字节
	// Header Checksum
	headerChecksum := packet[10:12]
	_ = binary.BigEndian.Uint16(headerChecksum)
	// 第12 13 14 15字节
	// src 占用 32 位
	srcField := packet[12:16]
	srcIp := convIP([4]byte(srcField))
	// 第16 17 18 19字节
	// dst 占用 32 位
	dstField := packet[16:20]
	dstIp := convIP([4]byte(dstField))
	checkSumRes := checkSum(packet)
	if checkSumRes == 0 {
		fmt.Println("checkSum 通过", checkSumRes)
	}
	fmt.Println(
		version, ihl, dscp, ecn, totalLength, id, df, mf,
		offsetBytes, ttl, protocol, srcIp, dstIp,
	)
}

// convIP 转换为IP
func convIP(ip [4]byte) string {
	return fmt.Sprintf("%d:%d:%d:%d", ip[0], ip[1], ip[2], ip[3])
}

// checkSum 校验位
func checkSum(data []byte) uint16 {
	var sum uint32
	for i := 0; i < len(data); i += 2 {
		sum += uint32(binary.BigEndian.Uint16(data[i : i+2]))
	}
	if len(data)&1 == 1 {
		sum += uint32(data[len(data)-1]) << 8
	}
	for sum>>16 != 0 {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}
	return ^uint16(sum)
}
