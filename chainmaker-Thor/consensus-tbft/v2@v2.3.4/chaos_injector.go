package tbft


import (
	"fmt"
	"math/rand"
	"os/exec"
	"regexp"
	"time"
	"chainmaker.org/chainmaker/protocol/v2"
)

// 定义支持的 chaos 实验项，每个是一个 CLI 命令
var chaosCommands = []string{
	// CPU 类
	"blade create cpu load --cpu-percent 80 --timeout 30",
	"blade create cpu fullload --timeout 30",

	// 内存类
	"blade create mem load --mem-percent 90 --timeout 30",
	"blade create mem vm --mode ram --timeout 30",

	// 磁盘类
	"blade create disk fill --size 1000 --timeout 30",
	"blade create disk burn --timeout 30 --read --write",

	// 网络类（请根据实际网卡名修改 interface）
	"blade create network delay --time 3000 --interface eth0 --timeout 30",
	"blade create network loss --percent 50 --interface eth0 --timeout 30",
	"blade create network corrupt --percent 50 --interface eth0 --timeout 30",
	"blade create network duplicate --percent 30 --interface eth0 --timeout 30",
	"blade create network reorder --percent 30 --interface eth0 --timeout 30",

	// 进程类（请根据实际进程替换 process 名）
	"blade create process kill --process chainmaker",
	"blade create process stop --process chainmaker --timeout 30",

	// 文件类（模拟文件 IO 异常）
	"blade create file delay --path /tmp/test.txt --delay 3000 --timeout 30",
	"blade create file read-err --path /tmp/test.txt --timeout 30",
	"blade create file write-err --path /tmp/test.txt --timeout 30",

	// JVM 类（适用于运行在 JVM 上的进程）
	"blade create jvm delay --class com.example.MyClass --method test --time 3000 --timeout 30",
	"blade create jvm exception --class com.example.MyClass --method test --exception java.lang.RuntimeException --timeout 30",
	"blade create jvm return --class com.example.MyClass --method test --value 666 --timeout 30",

	// 时钟类（虚拟时间偏移）
	"blade create time offset --offset 3600 --timeout 30",
}

// 提取 uid 的正则表达式
var uidRegex = regexp.MustCompile(`uid:\s*([a-f0-9]+)`)


func ExecuteFineChaos(logger protocol.Logger) {
	logger.Infof("Executing Fine Chaos!!!!!!!!")
	rand.Seed(time.Now().UnixNano())
	cmdStr := chaosCommands[rand.Intn(len(chaosCommands))]

	logger.Infof("执行 Chaos 实验: %s\n", cmdStr)

	// 执行 chaosblade 实验
	cmd := exec.Command("bash", "-c", cmdStr)
	outputBytes, err := cmd.CombinedOutput()
	output := string(outputBytes)

	if err != nil {
		logger.Errorf("注入失败: %v\n输出:\n%s\n", err, output)
		return
	}
	logger.Infof("实验输出:\n%s\n", output)

	// 提取 UID
	matches := uidRegex.FindStringSubmatch(output)
	if len(matches) < 2 {
		logger.Errorf("未能提取实验 UID，跳过销毁步骤")
		return
	}
	uid := matches[1]
	logger.Infof("成功获取 UID: %s\n", uid)

	// 等待实验生效并结束（确保 timeout 生效）
	time.Sleep(35 * time.Second) // 比 timeout 稍久一点

	// 销毁实验
	destroyCmd := exec.Command("blade", "destroy", uid)
	destroyOut, destroyErr := destroyCmd.CombinedOutput()
	if destroyErr != nil {
		fmt.Printf("销毁失败: %v\n输出:\n%s\n", destroyErr, destroyOut)
		return
	}
	fmt.Printf("成功销毁实验 UID %s，输出:\n%s\n", uid, destroyOut)
}

func main() {
	// 示例：调用一次
	//ExecuteFineChaos()

	// 也可以定时执行
	// ticker := time.NewTicker(1 * time.Minute)
	// for range ticker.C {
	//     executeFineChaos()
	// }
}