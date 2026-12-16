package pace

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Counters are the whole server's, not this container's: Docker shows the host's /proc/stat and /proc/meminfo inside a container.
// They are the numbers the monitoring's node-exporter reads, taken at the source so captions do not wait for its 15 s rounds and do
// not need monitoring to be up.
type Counters struct {
	Busy, Total float64 // processor time since the server started; time the host gave to other customers counts as busy
	Free        float64 // share of memory that is available, 0 to 1
}

// Host reads the server's counters from dir ("/proc").
func Host(dir string) func() (Counters, error) {
	return func() (c Counters, err error) {
		stat, err := os.ReadFile(filepath.Join(dir, "stat"))
		if err != nil {
			return c, err
		}
		line, _, _ := strings.Cut(string(stat), "\n")
		f := strings.Fields(line)
		if len(f) < 9 || f[0] != "cpu" {
			return c, errors.New("no processor line in stat")
		}
		// user nice system idle iowait irq softirq steal; the guest times after them are already in user and nice.
		for i, s := range f[1:9] {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return c, err
			}
			c.Total += v
			if i != 3 && i != 4 {
				c.Busy += v
			}
		}
		mem, err := os.Open(filepath.Join(dir, "meminfo"))
		if err != nil {
			return c, err
		}
		defer mem.Close()
		var total, free float64
		for lines := bufio.NewScanner(mem); lines.Scan(); {
			f := strings.Fields(lines.Text())
			if len(f) < 2 {
				continue
			}
			switch f[0] {
			case "MemTotal:":
				total, _ = strconv.ParseFloat(f[1], 64)
			case "MemAvailable:":
				free, _ = strconv.ParseFloat(f[1], 64)
			}
		}
		if total <= 0 {
			return c, errors.New("no memory total in meminfo")
		}
		c.Free = free / total
		return c, nil
	}
}
