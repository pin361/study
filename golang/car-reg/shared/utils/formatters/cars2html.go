package formatters

import (
	"bytes"
	"car-reg/model/domain"
	"fmt"
	"text/tabwriter"
)

func Cars2HtmlTable(cars []domain.TGarageCar) string {
	var tableBuffer bytes.Buffer
	writer := tabwriter.NewWriter(&tableBuffer, 0, 0, 2, ' ', 0)

	fmt.Fprintln(writer, "Brand\tModel\tYear\tGas\tVIN")
	fmt.Fprintln(writer, "--\t-----\t-----\t--\t--\t----")

	for _, car := range cars {
		fmt.Fprintf(writer, "%s\t%s\t%d\t%s\t%s\n",
			car.CarFactory, car.CarModel, car.YearOfManufacture, car.Gas, car.VIN)
	}
	writer.Flush()

	htmlTable := fmt.Sprintf("<pre>%s</pre>", tableBuffer.String())

	return htmlTable
}
