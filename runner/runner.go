package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/moby/moby/client"
)

func workdir(job Job) (string, error) {
	if job.Workdir == "" {
		return os.Getwd()
	}

	return filepath.Abs(job.Workdir)
}

func Run(cfg Config) error {

	var cli *client.Client
	defer func() {
		if cli != nil {
			cli.Close()
		}
	}()
	var err error

	for _, job := range cfg.Jobs { // με τη σειρά της λίστας
		kind := job.Kind
		if kind == "" {
			kind = cfg.Kind // default του pipeline
		}

		fmt.Printf("Executing Job %s (%s)\n", job.Name, kind)
		switch kind {
		case "os":
			err = runOS(job)
		case "docker":
			if cli == nil {
				cli, err = client.New(client.FromEnv)
			}
			if err == nil {
				err = runDocker(context.Background(), cli, job)
			}
		default:
			err = fmt.Errorf("unknown kind %q", kind)
		}
		if err != nil {
			return fmt.Errorf("job %s: %w", job.Name, err) // σταματάει στο πρώτο λάθος
		}
	}
	return nil
}
