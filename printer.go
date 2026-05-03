package main

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
)

type Printer struct{}

func NewPrinter() *Printer {
	return &Printer{}
}

func (p *Printer) Render(servers []*Server) error {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header([]string{"IP", "Ping", "IPMI OK", "MAC", "Vendor", "Model", "Serial"})

	var icmpOks, ipmiOks int
	vendors := make(map[string]int)
	models := make(map[string]int)

	for _, r := range servers {
		if r.ICMPOk {
			icmpOks++
		}

		if r.CollectDataOk {
			ipmiOks++
		}

		vendors[p.na(r.Info.VendorName)]++
		models[p.na(r.Info.ModelName)]++

		err := table.Append([]string{
			r.IP.String(),
			p.ok(r.ICMPOk),
			p.ok(r.CollectDataOk),
			p.na(r.Info.InterfaceMac),
			p.na(r.Info.VendorName),
			p.na(r.Info.ModelName),
			p.na(r.Info.SerialNumber),
		})

		if err != nil {
			return fmt.Errorf("Error appending row: %s", err)
		}
	}

	var vendorsGroup string
	for vendor, count := range vendors {
		vendorsGroup += fmt.Sprintf("\n %s: %d,", vendor, count)
	}

	var modelsGroup string
	for model, count := range models {
		modelsGroup += fmt.Sprintf("\n %s: %d,", model, count)
	}

	table.Footer([]string{
		"",
		fmt.Sprintf("%d (%d)", icmpOks, len(servers)),
		fmt.Sprintf("%d (%d)", ipmiOks, len(servers)),
		"",
		vendorsGroup,
		modelsGroup,
		"",
	})

	return table.Render()
}

func (p *Printer) ok(v bool) string {
	if v {
		return "+"
	}
	return "X"
}

func (p *Printer) na(v string) string {
	if v != "" {
		return v
	}

	return "N/A"
}
