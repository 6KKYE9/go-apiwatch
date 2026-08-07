package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"go-apiwatch/internal/watch"
)

func run() error {
	timeout := flag.Duration("timeout", 10*time.Second, "请求超时")
	continuous := flag.Bool("continuous", false, "持续监控")
	interval := flag.Duration("interval", 30*time.Second, "监控间隔")
	flag.Parse()

	urls := flag.Args()
	if len(urls) == 0 {
		return fmt.Errorf("请提供要检查的 URL")
	}

	doCheck := func() {
		results := watch.CheckAll(urls, *timeout)
		for _, r := range results {
			status := "OK"
			if !r.OK() {
				if r.Error != "" {
					status = r.Error
				} else {
					status = fmt.Sprintf("HTTP %d", r.StatusCode)
				}
			}
			fmt.Printf("[%s] %s %s (%v)\n",
				r.Time.Format("15:04:05"),
				r.URL,
				status,
				r.Duration.Truncate(time.Millisecond))
		}
		s := watch.Summarize(results)
		fmt.Printf("--- 总计 %d，通过 %d，失败 %d，平均 %v ---\n",
			s.Total, s.OK, s.Fail, s.AvgTime.Truncate(time.Millisecond))
	}

	doCheck()
	if *continuous {
		ticker := time.NewTicker(*interval)
		defer ticker.Stop()
		for range ticker.C {
			fmt.Println(strings.Repeat("-", 40))
			doCheck()
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
