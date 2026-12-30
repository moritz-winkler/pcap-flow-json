package main
import ("encoding/json"; "flag"; "fmt"; "os")
type Flow struct { Src string `json:"src"`; Bytes int64 `json:"bytes"` }
func main() {
	quiet := flag.Bool("q", false, "")
	flag.Parse()
	p := os.Getenv("PCAP_PATH")
	fi, err := os.Stat(p)
	if err != nil { if !*quiet { fmt.Fprintln(os.Stderr, err) }; os.Exit(1) }
	b, _ := json.Marshal(Flow{Src: p, Bytes: fi.Size()})
	fmt.Println(string(b))
}