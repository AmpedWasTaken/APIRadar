package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/AmpedWasTaken/APIRadar/internal/crawl"
)

func scanCommand(args []string,out,stderr io.Writer)error {
	fs:=flag.NewFlagSet("scan",flag.ContinueOnError)
	fs.SetOutput(stderr)
	target:=fs.String("url","","authorized HTTP(S) starting URL")
	authorized:=fs.Bool("authorized",false,"confirm permission to crawl")
	workers:=fs.Int("workers",4,"concurrent requests (1-8)")
	pages:=fs.Int("max-pages",100,"maximum requests (1-500)")
	depth:=fs.Int("depth",3,"link depth (0-5)")
	proxy:=fs.String("proxy","","fixed HTTP(S) inspection proxy")
	asJSON:=fs.Bool("json",false,"output JSON")
	details:=fs.Bool("details",false,"show field and evidence details")
	if err:=fs.Parse(args);err!=nil {if errors.Is(err,flag.ErrHelp){return nil};return err}
	if fs.NArg()!=0 {return errors.New("unexpected scan arguments")}
	ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt)
	defer stop()
	ctx,cancel:=context.WithTimeout(ctx,2*time.Minute)
	defer cancel()
	r,err:=crawl.Scan(ctx,crawl.Config{URL:*target,Authorized:*authorized,Workers:*workers,MaxPages:*pages,MaxDepth:*depth,Proxy:*proxy})
	if err!=nil {return err}
	if *asJSON {
		e:=json.NewEncoder(out);e.SetIndent("","  ");return e.Encode(r)
	}
	fmt.Fprintln(out,"  (*)  APIRADAR\n  API Reconnaissance & Discovery")
	fmt.Fprintln(out)
	for _,e:=range r.Endpoints {
		fmt.Fprintf(out,"  %-7s %q  [%d response fields]\n",e.Method,e.Origin+e.Path,len(e.ResponseFields))
		if *details {
			fmt.Fprintf(out,"    evidence: %q\n",e.Evidence)
			for _,source:=range e.Sources {fmt.Fprintf(out,"    source: %q\n",source)}
			for _,p:=range e.ResponseFields {fmt.Fprintf(out,"    response %q %q\n",p.Name,p.Type)}
			for _,p:=range e.Parameters {fmt.Fprintf(out,"    %-9q %q %q\n",p.In,p.Name,p.Type)}
		}
	}
	fmt.Fprintf(out,"\n  %d inventory entries | %d requests | %d resources analyzed | %d errors | truncated: %t\n",len(r.Endpoints),r.Requests,r.Resources,r.Errors,r.Truncated)
	if r.StopReason!="" {fmt.Fprintf(out,"  Stopped: %s\n",r.StopReason)}
	return nil
}
