package runner

import (
	"os"
	"os/exec"
	"strings"
)

func runOS(job Job) error {
	dir, err := workdir(job)
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	cmd := exec.Command("bwrap",
		"--ro-bind", "/", "/", // whole system is read-only
		"--dev", "/dev", "--proc", "/proc",
		"--tmpfs", "/tmp", "--tmpfs", "/run", // hides the docker socket, agents, etc.
		"--tmpfs", home, // hides ssh keys and credentials
		"--ro-bind-try", "/etc/resolv.conf", "/etc/resolv.conf", // resolve dns
		"--bind", dir, dir, // only the project is writable (keep this after the tmpfs lines)
		"--chdir", dir,
		"--unshare-all", // blocks everything even network
		"--share-net",   // allow network, still hide other processes
		"--die-with-parent",
		"--clearenv", "--setenv", "PATH", "/usr/local/bin:/usr/bin:/bin", "--setenv", "HOME", "/tmp",
		"sh", "-ec", strings.Join(job.Commands, "\n"),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
