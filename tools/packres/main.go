package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/6-BennyLi-9/morld/assets"
)

func main() {
	src := flag.String("src", "assets", "资源源目录")
	dst := flag.String("out", "bin/"+assets.DefaultName, "输出资源包路径")
	flag.Parse()

	if err := assets.Pack(*src, *dst); err != nil {
		fmt.Fprintln(os.Stderr, "pack assets:", err)
		os.Exit(1)
	}
	fmt.Printf("packed assets into %s\n", *dst)
}
