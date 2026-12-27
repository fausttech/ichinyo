package runner

import (
	"encoding/json"

	"github.com/google/go-jsonnet"
)

type Config struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Jobs []Job  `json:"jobs"`
}

type Job struct {
	Name     string   `json:"name"`
	Kind     string   `json:"kind"`
	Workdir  string   `json:"workdir"`
	Image    string   `json:"image"`
	Commands []string `json:"commands"`
}

func ReadConfig(path string) (Config, error) {
	var cfg Config
	vm := jsonnet.MakeVM()
	vm.ExtVar("env", "prod")                                    // read with std.extVar("env")
	vm.Importer(&jsonnet.FileImporter{JPaths: []string{"lib"}}) // extra import search libs
	vm.MaxStack = 500                                           // recursion limit
	out, err := vm.EvaluateFile(path)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal([]byte(out), &cfg)
	return cfg, err
}
