// assetmedia put DIR MIME < file or assetmedia check DIR < metadata.json
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/media"
)

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 3 && args[0] == "put" {
		c, err := media.Put(args[1], args[2], in)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(c)
	}
	if len(args) == 2 && args[0] == "check" {
		var c media.Content
		data, err := io.ReadAll(io.LimitReader(in, 4097))
		if err != nil || len(data) > 4096 || json.Unmarshal(data, &c) != nil {
			return fmt.Errorf("invalid metadata input")
		}
		canonical, err := json.Marshal(c)
		if err != nil || !bytes.Equal(bytes.TrimSpace(data), canonical) {
			return fmt.Errorf("expected canonical assetmedia metadata")
		}
		return c.Check(args[1])
	}
	return fmt.Errorf("usage: assetmedia put DIR MIME < file | assetmedia check DIR < metadata.json")
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
