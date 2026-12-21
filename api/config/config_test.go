package config

import "fmt"

func ExampleConfig_SurgeonDir() {
	cfg := Config{AssetsDir: "/somewhere/"}
	fmt.Println(cfg.SurgeonDir(5))
	// Output: /somewhere/5
}
