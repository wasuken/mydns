package main

import (
    "fmt"
    // "log"
    // "net"
    "github.com/miekg/dns"
    "github.com/BurntSushi/toml"
    "os"
)

type Zone struct {
    Zone    ZoneMeta  `toml:"zone"`
    Records []Record  `toml:"records"`
}

type ZoneMeta struct {
    Origin string `toml:"origin"`
    TTL    int    `toml:"ttl"`
}

type Record struct {
    Name    string `toml:"name"`
    Type    string `toml:"type"`
    TTL     int    `toml:"ttl"`
    Data    string `toml:"data"`
    // MX用
    Prio    int    `toml:"prio"`
    // SOA用
    Mname   string `toml:"mname"`
    Rname   string `toml:"rname"`
    Serial  int    `toml:"serial"`
    Refresh int    `toml:"refresh"`
    Retry   int    `toml:"retry"`
    Expire  int    `toml:"expire"`
    Minimum int    `toml:"minimum"`
}

var config Zone

func searchRecord(qtype, name string) (*Record, bool) {
    for _, r := range config.Records {
	if r.Type == qtype && r.Name == name {
	    return &r, true
	}
    }
    return nil, false
}

func dnsRequestHandler(w dns.ResponseWriter, r *dns.Msg){
    fmt.Println(r.Question)
    for _, q := range r.Question {
	rec, isFound := searchRecord(dns.TypeToString[q.Qtype], q.Name)
	if isFound {
	    fmt.Println("Hit:")
	    fmt.Println(rec)
	    m := new(dns.Msg)
	    m.SetReply(r)
	    var rrStr string
	    switch rec.Type {
	    case "MX":
		rrStr = fmt.Sprintf("%s %d IN MX %d %s", rec.Name, rec.TTL, rec.Prio, rec.Data)
	    case "SOA":
		rrStr = fmt.Sprintf("%s %d IN SOA %s %s %d %d %d %d %d", rec.Name, rec.TTL, rec.Mname, rec.Rname, rec.Serial, rec.Refresh, rec.Retry, rec.Expire, rec.Minimum)
	    default:
		rrStr = fmt.Sprintf("%s %d IN %s %s", rec.Name, rec.TTL, rec.Type, rec.Data)
	    }
	    rr, errr := dns.NewRR(rrStr)
	    if errr == nil {
		m.Answer = append(m.Answer, rr)
	    }
	    w.WriteMsg(m)
	}
    }
}

func main() {
    config_file_path := "./config.toml"
    _, err := os.Stat(config_file_path)
    if err != nil {
	panic(err)
    }
    _, er:= toml.DecodeFile(config_file_path, &config)
    if er != nil {
	panic(er)
    }
    fmt.Println("read config:")
    fmt.Println(config)
    fmt.Println("====== dns info =====")

    dns.HandleFunc(".", dnsRequestHandler)
    dns.ListenAndServe(":5053", "udp", nil)
}
