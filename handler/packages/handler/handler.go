package handler

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
)

// accessCount はプロセス起動時に 0 で、sayHello が呼ばれるたびに 1 増える。
var accessCount atomic.Int64

func ServeHTTP(endpoint string) {
	http.HandleFunc("/", sayHello)

	log.Printf("Starting server on %s\n", endpoint)
	if err := http.ListenAndServe(endpoint, nil); err != nil {
		log.Fatal(err)
	}
}

func sayHello(w http.ResponseWriter, r *http.Request) {
	WriteInfo(w)

	w.Header().Set("Content-Type", "text/plain")
}

func WriteInfo(w io.Writer) {
	count := accessCount.Add(1)

	fmt.Fprintln(w, "Hello, World!")
	fmt.Fprintf(w, "Access count: %d\n", count)

	osrelease, err := os.ReadFile("/etc/os-release")
	if err != nil {
		fmt.Fprintf(w, "Error reading /etc/os-release: %v\n", err)
	} else {
		fmt.Fprintln(w, string(osrelease))
	}

	adddrs, err := net.LookupHost("lambda.ap-northeast-1.amazonaws.com")

	if err != nil {
		fmt.Fprintf(w, "Error looking up address: %v\n", err)
	} else {
		for _, addr := range adddrs {
			fmt.Fprintln(w, addr)
		}
	}

	ppid := os.Getppid()
	base := fmt.Sprintf("/proc/%d", ppid)
	ppidCmdline, err := os.ReadFile(base + "/cmdline")
	ppidCmdlineStr := strings.ReplaceAll(strings.TrimRight(string(ppidCmdline), "\x00"), "\x00", " ")
	if err != nil {
		fmt.Fprintf(w, "Error reading %s/cmdline: %v\n", base, err)
	} else {
		fmt.Fprintf(w, "Parent process cmdline: %s\n", ppidCmdlineStr)
	}
}
