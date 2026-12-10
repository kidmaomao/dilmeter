// Command cn149key issues a device-bound activation from the author's private JSON.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gitlab.com/prilus/mabidilmeter/internal/cn149key"
)

// The standalone Windows build opens a prompt when started without arguments.
var promptOnLaunch string

func main() {
	source := flag.String("config", "", "path to the private CN149 configuration")
	device := flag.String("device", "", "recipient's device code; defaults to this Windows user's device code")
	interactive := flag.Bool("interactive", promptOnLaunch == "yes" && len(os.Args) == 1, "prompt for a device code")
	flag.Parse()

	if *interactive {
		input := bufio.NewReader(os.Stdin)
		err := issueInteractively(input, *source)
		if err != nil {
			fmt.Fprintln(os.Stderr, "生成失败。", err)
		}
		fmt.Println("\n按回车关闭窗口。")
		_, _ = input.ReadString('\n')
		if err != nil {
			os.Exit(1)
		}
		return
	}

	dir, err := issue(*source, *device)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(dir)
}

func issueInteractively(input *bufio.Reader, source string) error {
	fmt.Print("请粘贴玩家的 CN149 设备码，然后按回车。")
	fmt.Println()
	line, err := input.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	device := strings.TrimSpace(line)
	if device == "" {
		return errors.New("请输入玩家的设备码")
	}

	dir, err := issue(source, device)
	if err != nil {
		return err
	}
	fmt.Println("已生成激活码。请将下面文件中的整行文字发给这位玩家。")
	fmt.Println(filepath.Join(dir, "CN149-activation.txt"))
	return nil
}

func issue(source, device string) (string, error) {
	privateDir, err := cn149key.PrivateDir()
	if err != nil {
		return "", err
	}
	if source == "" {
		source = filepath.Join(privateDir, "cn149-damage.json")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return "", err
	}
	defer clear(data)
	config, err := cn149key.ParseLegacyConfig(data)
	if err != nil {
		return "", err
	}
	defer clear(config[:])

	if device == "" {
		device, err = cn149key.LocalDeviceCode()
		if err != nil {
			return "", err
		}
	}
	activation, err := cn149key.SealForDevice(config, device)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(privateDir, 0700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(privateDir, "cn149-device-activation-")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "CN149-activation.txt"), []byte(activation+"\n"), 0600); err != nil {
		return "", err
	}
	return dir, nil
}
