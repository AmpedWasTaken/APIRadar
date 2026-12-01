package importer

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

type namedValue struct { Name string }
type harRequest struct {
	Method string
	URL string
	QueryString []namedValue
	Headers []namedValue
	PostData struct {
		MimeType string
		Text string
		Params []namedValue
	}
}

func HAR(data []byte, dst *inventory.Inventory) error {
	var doc struct { Log *struct { Entries []struct {
		Request harRequest
		Response struct { Status int; Content struct { MimeType string } }
	} } }
	if err := json.Unmarshal(data,&doc); err != nil { return fmt.Errorf("HAR: %w",err) }
	if doc.Log == nil { return fmt.Errorf("HAR: missing log") }
	for _, entry := range doc.Log.Entries {
		r := entry.Request
		u,err := url.Parse(r.URL)
		if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || !method(r.Method) { continue }
		e := inventory.Endpoint{Origin:u.Scheme+"://"+u.Host,Method:r.Method,Path:u.EscapedPath(),Evidence:[]string{"har"}}
		if e.Path == "" { e.Path = "/" }
		add := func(name,location,kind string) {
			if name != "" { e.Parameters = append(e.Parameters,inventory.Parameter{Name:name,In:location,Type:kind,Source:"har"}) }
		}
		for name := range u.Query() { add(name,"query","") }
		for _, p := range r.QueryString { add(p.Name,"query","") }
		for _, h := range r.Headers { add(strings.ToLower(h.Name),"header","") }
		for _, p := range r.PostData.Params { add(p.Name,"body","") }
		if strings.Contains(strings.ToLower(r.PostData.MimeType),"json") {
			var value any
			d := json.NewDecoder(strings.NewReader(r.PostData.Text))
			d.UseNumber()
			if d.Decode(&value)==nil {
				fields(value,"",0,func(n,t string){ add(n,"body",t) })
			}
		}
		if entry.Response.Status >= 100 && entry.Response.Status <= 599 { e.StatusCodes=[]int{entry.Response.Status} }
		if m:=entry.Response.Content.MimeType;m!="" { e.MediaTypes=[]string{strings.TrimSpace(strings.SplitN(m,";",2)[0])} }
		dst.Add(e)
	}
	return nil
}

func fields(value any,path string,depth int,add func(string,string)) {
	if depth > 16 { return }
	kind := ""
	switch v := value.(type) {
	case map[string]any:
		kind="object"
		for k,child:=range v { next:=k; if path!="" { next=path+"."+k }; fields(child,next,depth+1,add) }
	case []any:
		kind="array"
		for _,child:=range v { fields(child,path+"[]",depth+1,add) }
	case string: kind="string"
	case json.Number: kind="number"
	case bool: kind="boolean"
	case nil: kind="null"
	}
	if path!="" && kind!="" { add(path,kind) }
}

func method(s string) bool {
	switch strings.ToUpper(s) {
	case "GET","POST","PUT","PATCH","DELETE","HEAD","OPTIONS","TRACE","CONNECT": return true
	}
	return false
}

type schema struct {
	Type string
	Properties map[string]schema
	Required []string
	Items *schema
}
type parameter struct {
	Name string
	In string
	Required bool
	Schema schema
}
type operation struct {
	Parameters []parameter
	RequestBody struct { Content map[string]struct { Schema schema } }
}

func OpenAPI(data []byte,dst *inventory.Inventory) error {
	var doc struct {
		OpenAPI string
		Paths map[string]map[string]json.RawMessage
	}
	if err:=json.Unmarshal(data,&doc);err!=nil { return fmt.Errorf("OpenAPI: %w",err) }
	if !strings.HasPrefix(doc.OpenAPI,"3.") || doc.Paths==nil { return fmt.Errorf("expected OpenAPI 3.x JSON with paths") }
	for path,item:=range doc.Paths {
		if !strings.HasPrefix(path,"/") { continue }
		var common []parameter
		if raw:=item["parameters"];raw!=nil {
			if err:=json.Unmarshal(raw,&common);err!=nil { return fmt.Errorf("path parameters: %w",err) }
		}
		for m,raw:=range item {
			if !method(m) { continue }
			var op operation
			if err:=json.Unmarshal(raw,&op);err!=nil { return fmt.Errorf("operation: %w",err) }
			e:=inventory.Endpoint{Method:m,Path:path,Evidence:[]string{"openapi"}}
			params:=map[[2]string]parameter{}
			for _,group:=range [][]parameter{common,op.Parameters} {
				for _,p:=range group { if p.Name!="" && p.In!="" { params[[2]string{p.Name,p.In}]=p } }
			}
			for _,p:=range params { e.Parameters=append(e.Parameters,inventory.Parameter{Name:p.Name,In:p.In,Type:p.Schema.Type,Required:p.Required,Source:"openapi"}) }
			for _,c:=range op.RequestBody.Content { schemaFields(c.Schema,"",0,&e) }
			dst.Add(e)
		}
	}
	return nil
}

func schemaFields(s schema,path string,depth int,e *inventory.Endpoint) {
	if depth>16 { return }
	for name,child:=range s.Properties {
		p:=name
		if path!="" { p=path+"."+name }
		required:=false
		for _,r:=range s.Required { if r==name { required=true;break } }
		e.Parameters=append(e.Parameters,inventory.Parameter{Name:p,In:"body",Type:child.Type,Required:required,Source:"openapi"})
		schemaFields(child,p,depth+1,e)
	}
	if s.Items!=nil { schemaFields(*s.Items,path+"[]",depth+1,e) }
}
