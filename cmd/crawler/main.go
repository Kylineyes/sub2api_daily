// Package main 是 sub2api 原始数据爬取命令行入口。
package main

import (
	"flag"
	"log"

	"sub2api_daily/internal/config"
	"sub2api_daily/internal/crawl"
)

// main 解析命令行参数并执行一次原始数据爬取。
func main() {
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	outDir := flag.String("out", "data", "原始数据输出目录")
	start := flag.String("start", "", "用量数据起始日期(YYYY-MM-DD)，默认站点当天")
	end := flag.String("end", "", "用量数据结束日期(YYYY-MM-DD)，默认站点当天")
	flag.Parse()

	log.SetFlags(log.LstdFlags)

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	runner, err := crawl.New(cfg, *outDir)
	if err != nil {
		log.Fatalf("初始化爬虫失败: %v", err)
	}
	if err := runner.Run(*start, *end); err != nil {
		log.Fatalf("爬取失败: %v", err)
	}
	log.Printf("全部完成，原始数据目录: %s", *outDir)
}
