package runner

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

func runDocker(ctx context.Context, cli *client.Client, job Job) error {
	dir, err := workdir(job)
	if err != nil {
		return err
	}

	pull, err := cli.ImagePull(ctx, job.Image, client.ImagePullOptions{})
	if err != nil {
		return err
	}
	defer pull.Close()
	if err := pull.Wait(ctx); err != nil {
		return err
	}

	var commands []string
	if len(job.Commands) > 0 {
		commands = []string{"sh", "-ec", strings.Join(job.Commands, "\n")}
	}

	c, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image:      job.Image,
			Cmd:        commands,
			WorkingDir: dir,
			User:       fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
			Env:        []string{"HOME=/tmp"},
		},
		HostConfig: &container.HostConfig{Binds: []string{dir + ":" + dir}},
	})
	if err != nil {
		return err
	}
	defer cli.ContainerRemove(context.Background(), c.ID, client.ContainerRemoveOptions{Force: true})

	if _, err := cli.ContainerStart(ctx, c.ID, client.ContainerStartOptions{}); err != nil {
		return err
	}

	logs, err := cli.ContainerLogs(ctx, c.ID, client.ContainerLogsOptions{
		ShowStdout: true, ShowStderr: true, Follow: true,
	})
	if err != nil {
		return err
	}
	defer logs.Close()
	if _, err := stdcopy.StdCopy(os.Stdout, os.Stderr, logs); err != nil {
		return err
	}

	wait := cli.ContainerWait(ctx, c.ID, client.ContainerWaitOptions{})
	select {
	case err := <-wait.Error:
		return err
	case res := <-wait.Result:
		if res.StatusCode != 0 {
			return fmt.Errorf("exit code %d", res.StatusCode)
		}
	}
	return nil
}
