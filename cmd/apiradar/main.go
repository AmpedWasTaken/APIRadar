package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"net/url"
	"strings"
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
		fmt.Fprintln(out,"  (*)  APIRADAR\n  API Reconnaissance & Discovery\n\nUsage:\n  apiradar scan --url https://example.test --authorized [--json]\n  apiradar import --har capture.har [--openapi spec.json] [--spec-origin URL] [--details] [--json]\n  apiradar version")
		return nil
	}
	switch args[0] {
	case "version","--version": fmt.Fprintln(out,version);return nil
	case "scan": return scanCommand(args[1:],out,stderr)
	case "import":
		fs:=flag.NewFlagSet("import",flag.ContinueOnError)
		fs.SetOutput(stderr)
		har:=fs.String("har","","HAR capture")
		spec:=fs.String("openapi","","OpenAPI 3.x JSON document")
		asJSON:=fs.Bool("json",false,"write JSON inventory to stdout")
		details:=fs.Bool("details",false,"show field and evidence details")
		origin:=fs.String("spec-origin","","explicit HTTP(S) origin for the supplied OpenAPI spec")
		path:=fs.String("path","","filter by exact endpoint path")
		method:=fs.String("method","","filter by HTTP method")
		if err:=fs.Parse(args[1:]);err!=nil { if errors.Is(err,flag.ErrHelp){return nil};return err }
		if fs.NArg()!=0 || (*har=="" && *spec=="") { return errors.New("provide --har or --openapi") }
		if *har!="" && *har==*spec { return errors.New("HAR and OpenAPI inputs must be separate files") }
		if *origin!="" {
			if *spec=="" { return errors.New("--spec-origin requires --openapi") }
			u,err:=url.Parse(*origin)
			if err!=nil || u.Hostname()=="" || u.User!=nil || (u.Scheme!="http" && u.Scheme!="https") || (u.Path!="" && u.Path!="/") || u.RawQuery!="" || u.ForceQuery || u.Fragment!="" { return errors.New("--spec-origin must be an HTTP(S) origin without path or credentials") }
			*origin=u.Scheme+"://"+u.Host
		}
		dst:=inventory.New()
		for _,input:=range []struct{path string; parse func([]byte,*inventory.Inventory)error}{{*har,importer.HAR},{*spec,importer.OpenAPI}} {
			if input.path=="" {continue}
			data,err:=read(input.path)
			if err!=nil {return err}
			if input.path==*spec && *origin!="" && *har!=*spec {
				tmp:=inventory.New()
				if err=input.parse(data,tmp);err!=nil {return err}
				for _,e:=range tmp.Endpoints() { e.Origin=*origin;dst.Add(e) }
			} else if err=input.parse(data,dst);err!=nil {return err}
		}
		endpoints:=inventory.LinkTemplates(dst.Endpoints())
		filtered:=make([]inventory.Endpoint,0,len(endpoints))
		for _,e:=range endpoints {
			if *path!="" && e.Path!=*path { continue }
			if *method!="" && e.Method!=strings.ToUpper(*method) { continue }
			filtered=append(filtered,e)
		}
		endpoints=filtered
		if *asJSON {
			enc:=json.NewEncoder(out)
			enc.SetIndent("","  ")
			return enc.Encode(struct{Version string `json:"version"`; Endpoints []inventory.Endpoint `json:"endpoints"`}{version,endpoints})
		}
		fmt.Fprintln(out,"  (*)  APIRADAR\n  API Reconnaissance & Discovery")
		fmt.Fprintln(out)
		for _,e:=range endpoints {
			fmt.Fprintf(out,"  %-7s %q  [%d parameters, %d response fields]\n",e.Method,e.Origin+e.Path,len(e.Parameters),len(e.ResponseFields))
			if *details {
				fmt.Fprintf(out,"    evidence: %q\n",e.Evidence)
				for _,p:=range append(append([]inventory.Parameter{},e.Parameters...),e.ResponseFields...) { fmt.Fprintf(out,"    %-9q %q %q (%q)\n",p.In,p.Name,p.Type,p.Source) }
				for _,p:=range e.TemplateCandidates { fmt.Fprintf(out,"    template candidate: %q\n",p) }
			}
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
