package main

import (
	"fmt"
	"io"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func printEndpoints(out io.Writer, endpoints []inventory.Endpoint, details bool) {
	for _, endpoint := range endpoints {
		fmt.Fprintf(out, "  %-7s %q  [%d parameters, %d response fields]\n",
			endpoint.Method, endpoint.Origin+endpoint.Path,
			len(endpoint.Parameters), len(endpoint.ResponseFields))

		if !details {
			continue
		}
		fmt.Fprintf(out, "    Evidence: %s %q\n", inventory.ClassifyEvidence(endpoint.Evidence), endpoint.Evidence)
		if len(endpoint.RouteCategories) > 0 {
			fmt.Fprintf(out, "    Groups:   %q\n", endpoint.RouteCategories)
		}
		if endpoint.RouteProfile.Family != "" {
			fmt.Fprintf(out, "    Family:   %q\n", endpoint.RouteProfile.Family)
		}
		if endpoint.RouteProfile.Structure != "" {
			fmt.Fprintf(out, "    Structure: %q | %d resources | %d identifiers\n", endpoint.RouteProfile.Structure, endpoint.RouteProfile.ResourceDepth, endpoint.RouteProfile.IdentifierCount)
		}
		if endpoint.RouteProfile.Operation != "" {
			fmt.Fprintf(out, "    Operation: %q\n", endpoint.RouteProfile.Operation)
		}
		if len(endpoint.RouteProfile.Actions) > 0 {
			fmt.Fprintf(out, "    Actions:  %q\n", endpoint.RouteProfile.Actions)
		}
		for _, indicator := range endpoint.AuthIndicators {
			fmt.Fprintf(out, "    Auth:     %q\n", indicator)
		}
		for _, mediaType := range endpoint.RequestMediaTypes {
			fmt.Fprintf(out, "    Request:  %q\n", mediaType)
		}
		for _, source := range endpoint.Sources {
			fmt.Fprintf(out, "    Source:   %q\n", source)
		}
		for _, parameter := range endpoint.Parameters {
			fmt.Fprintf(out, "    %-9q %q %q (%q)\n",
				parameter.In, parameter.Name, parameter.Type, parameter.Source)
		}
		for _, field := range endpoint.ResponseFields {
			fmt.Fprintf(out, "    response  %q %q (%q)\n", field.Name, field.Type, field.Source)
		}
		if len(endpoint.RelatedMethods) > 0 {
			fmt.Fprintf(out, "    Related methods: %q\n", endpoint.RelatedMethods)
		}
		if endpoint.MethodlessReference {
			fmt.Fprintln(out, "    Related reference: method not established")
		}
		for _, candidate := range endpoint.TemplateCandidates {
			fmt.Fprintf(out, "    Template: %q\n", candidate)
		}
	}
}
