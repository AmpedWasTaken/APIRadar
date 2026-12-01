package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"github.com/AmpedWasTaken/APIRadar/internal/importer"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

const version = "0.1.0-dev"
const maxInput = 64 << 20

func main() {
	if err:=run(os.Args[1:],os.Stdout,os.Stderr);err!=nil {
		fmt.Fprintln(os.Stderr,"apiradar:",err)
		os.Exit(1)
	}
}

func run(args []string,out,stderr io.Writer) error {
	if len(args)==0 || args[0]=="help" || args[0]=="--help" {
		fmt.Fprintln(out,"  (*)  APIRADAR\n  API Reconnaissance & Discovery\n\nUsage:\n  apiradar import --har capture.har [--openapi spec.json] [--json]\n  apiradar version")
		return nil
	}
	switch args[0] {
	case "version","--version": fmt.Fprintln(out,version);return nil
	case "import":
		fs:=flag.NewFlagSet("import",flag.ContinueOnError)
		fs.SetOutput(stderr)
		har:=fs.String("har","","HAR capture")
		spec:=fs.String("openapi","","OpenAPI 3.x JSON document")
		asJSON:=fs.Bool("json",false,"write JSON inventory to stdout")
		if err:=fs.Parse(args[1:]);err!=nil { if errors.Is(err,flag.ErrHelp){return nil};return err }
		if fs.NArg()!=0 || (*har=="" && *spec=="") { return errors.New("provide --har or --openapi") }
		dst:=inventory.New()
		for _,input:=range []struct{path string; parse func([]byte,*inventory.Inventory)error}{{*har,importer.HAR},{*spec,importer.OpenAPI}} {
			if input.path=="" {continue}
			data,err:=read(input.path)
			if err!=nil {return err}
			if err=input.parse(data,dst);err!=nil {return err}
		}
		endpoints:=dst.Endpoints()
		if *asJSON {
			enc:=json.NewEncoder(out)
			enc.SetIndent("","  ")
			return enc.Encode(struct{Version string `json:"version"`; Endpoints []inventory.Endpoint `json:"endpoints"`}{version,endpoints})
		}
		fmt.Fprintln(out,"  (*)  APIRADAR\n  API Reconnaissance & Discovery")
		fmt.Fprintln(out)
		for _,e:=range endpoints {
			fmt.Fprintf(out,"  %-7s %s%s  [%d parameters]\n",e.Method,e.Origin,e.Path,len(e.Parameters))
		}
		fmt.Fprintf(out,"\n  %d endpoints\n",len(endpoints))
		return nil
	default: return fmt.Errorf("unknown command %q",args[0])
	}
}

func read(path string)([]byte,error) {
	f,err:=os.Open(path)
	if err!=nil {return nil,err}
	defer f.Close()
	data,err:=io.ReadAll(io.LimitReader(f,maxInput+1))
	if err!=nil {return nil,err}
	if len(data)>maxInput {return nil,errors.New("input exceeds 64 MiB")}
	return data,nil
}
