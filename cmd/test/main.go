package main

import (
	"fmt"
	"sic/server/check"
)

func main() {
	// h, err := check.DebCheck("/usr/sbin/sshd", "openssh-server", "https://mirrors.ustc.edu.cn/debian/pool/main/o/openssh/openssh-server_9.2p1-2%2bdeb12u5_amd64.deb")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(h)

	h, err := check.RpmCheck("/usr/bin/bash", "bash", "https://mirrors.ustc.edu.cn/rocky/9/BaseOS/x86_64/os/Packages/b/bash-5.1.8-9.el9.x86_64.rpm")
	if err != nil {
		panic(err)
	}
	fmt.Println(h)
}