// package main

// import (
// 	"fmt"
// 	"net"
// 	"sync"
// )
//⚠️⚠️⚠️⚠️⚠️没有并发的扫描器
// func main() {
// 	_, err := net.Dial("tcp", "scanme.nmap.org:80")
// 	if err != nil {
// 		fmt.Println(err)

// 	}

// }
// func main() {
// 	for i := 1; i <= 1024; i++ {
// 		address := fmt.Sprintf("scanme.nmap.org:%d", i)
// 		conn, err := net.Dial("tcp", address)
// 		//_, err := net.Dial("tcp", "scanme.nmap.org:80")

//			if err != nil {
//				fmt.Printf("%d端口已被关闭或者被过滤\n", i)
//				continue
//			}
//			conn.Close()
//			fmt.Printf("端口%d开放,连接成功\n", i)
//		}
//	}
//⚠️⚠️⚠️⚠️⚠️极速并发扫描器，但是缺乏同步
// func main() {
// 	for i := 1; i <= 1024; i++ {
// 		go func(j int) {
// 			address := fmt.Sprintf("scanme.nmap.org:%d", j)
// 			conn, err := net.Dial("tcp", address)
// 			if err != nil {
// 				return
// 			}
// 			conn.Close()
// 			fmt.Printf("%d open\n", j)

//			}(i)
//		}
//	}
//
// ⚠️⚠️⚠️⚠️⚠️使用WaitGroup进行同步扫描
// package main

// import (
// 	"fmt"
// 	"net"
// 	"sync"
// )

// func main() {
// 	var wg sync.WaitGroup
// 	for i := 1; i <= 1024; i++ {
// 		wg.Add(1)
// 		go func(j int) {
// 			//如果defer wg.Done()写在最后，其中如果有没有成功扫描的端口时，会导致代码跑不到defer那一行，导致计数器无法归零，造成死锁
// 			defer wg.Done()
// 			address := fmt.Sprintf("scanme.nmap.org:%d", j)
// 			conn, err := net.Dial("tcp", address)
// 			if err != nil {

// 				return
// 			}
// 			conn.Close()
// 			fmt.Printf("%d open\n", j)

// 		}(i)

// 	}
// 	wg.Wait()
// }

// //⚠️⚠️⚠️⚠️⚠️ 使用worker pool进行端口扫描
// package main

// import (
// 	"fmt"
// 	"net"
// 	"sync"
// 	"time"
// )

// // 处理工作流的worker函数
// func worker(port chan int, wg *sync.WaitGroup) {
// 	//每一个工作流从通道中抢任务，并不是全部遍历通道。。先处理再获取新任务
// 	for p := range port {
// 		defer wg.Done()
// 		address := fmt.Sprintf("scanme.nmap.org:%d", p)
// 		conn, err := net.DialTimeout("tcp", address, 2*time.Second)
// 		if err != nil {
// 			continue
// 		}
// 		conn.Close()
// 		fmt.Printf("%d open\n", p)
// 	}
// }

// func main() {
// 	ports := make(chan int, 100)
// 	var wg sync.WaitGroup
// 	for i := 0; i < cap(ports); i++ {
// 		go worker(ports, &wg)
// 	}
// 	for i := 1; i <= 1024; i++ {
// 		wg.Add(1)
// 		ports <- i
// 	}

// 	close(ports)
// 	wg.Wait()
// 	fmt.Println("扫描完成")
// }

// ⚠️⚠️⚠️⚠️⚠️⚠️⚠️使用多通道通信的端口扫描器  将打印结果进行排序
package main

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

func worker(ports, results chan int, wg *sync.WaitGroup) {

	for p := range ports {
		func(port int) {
			defer wg.Done()
			address := fmt.Sprintf("scanme.nmap.org:%d", p)
			conn, err := net.DialTimeout("tcp", address, 2*time.Second)
			if err != nil {

				return
			}
			conn.Close()
			results <- p
		}(p)
	}

}

func main() {
	ports := make(chan int, 100)
	results := make(chan int, 100)
	var wg sync.WaitGroup
	var openports []int

	for i := 0; i < cap(ports); i++ {

		go worker(ports, results, &wg)
	}
	go func() {
		for i := 1; i <= 1024; i++ {
			wg.Add(1)
			ports <- i
		}
		close(ports)
	}()
	//不单独设置线程来关闭通道的话，当results被写满后，如果还没有开始读results，
	//然后worker继续向results写数据时就会发生阻塞，阻塞的话worker也无法完成，wg.Wait也就无法完成，后续的读results也无法开始，导致死锁
	go func() {
		wg.Wait()

		close(results)
	}()
	for port := range results {
		openports = append(openports, port)
	}

	sort.Ints(openports)
	for _, port := range openports {
		fmt.Printf("%d open\n", port)
	}

}
