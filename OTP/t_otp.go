package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strconv"
	"time"
)

const secret = "tsZ1k28Olux7uaHmGHzDWxzrdMzH4nMzjr0M1R4QGqDdEbYV5YKCwCeVlSqixjrV"

func nowCode() {
	// 获取当前时间
	fmt.Println("Now Time: ", time.Now())
	fmt.Println("Now Bucket:", time.Now().Unix()/30)
	s2 := sha256.Sum256([]byte(secret + strconv.FormatInt(time.Now().Unix()/30, 10)))
	s2_6 := s2[:6]
	// 对10取模
	for i, v := range s2_6 {
		s2_6[i] = v % 10
	}
	fmt.Printf("fmt: %d\n", s2_6)
}

func generateTOTP() string {
	//secretBase32 := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte(secret))
	step := time.Now().Unix() / 30
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(step))
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write(buf[:])
	sum := mac.Sum(nil)

	// 计算偏移量
	offset := sum[len(sum)-1] & 0x0f
	code := uint32(sum[offset]&0x7f)<<24 |
		uint32(sum[offset+1]&0xff)<<16 |
		uint32(sum[offset+2]&0xff)<<8 |
		uint32(sum[offset+3]&0xff)
	code %= 1_000_000
	return fmt.Sprintf("%06d", code)
}

func main() {
	for {
		// fmt.Println(time.Now())
		// fmt.Println(generateTOTP())
		// time.Sleep(1*time.Second)
		fmt.Print()
		fmt.Print("请输入 TOTP 密码：")
		var totp string
		fmt.Scan(&totp)
		if totp == generateTOTP() {
			fmt.Println("校验通过")
		} else {
			fmt.Println("校验失败")
		}
	}
}
