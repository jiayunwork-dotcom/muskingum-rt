package cli

import (
	"fmt"
	"os"
)

func Run(args []string) int {
	if len(args) == 0 {
		return runServe([]string{})
	}
	switch args[0] {
	case "coeffs":
		return runCoeffs(args[1:])
	case "route":
		return runRoute(args[1:])
	case "example":
		return runExample(args[1:])
	case "serve":
		return runServe(args[1:])
	case "help", "-h", "--help":
		printHelp()
		return 0
	case "version":
		fmt.Println("muskingum-rt 1.0.0")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		return 2
	}
}

func printHelp() {
	fmt.Println(`muskingum-rt: Muskingum channel routing calculator

Usage:
  muskingum-rt                       start HTTP server on :8080
  muskingum-rt coeffs -K 2 -X 0.2 -dt 1
  muskingum-rt route -K 2 -X 0.2 -dt 1 -file example/triangle-inflow.json
  muskingum-rt example -file example/triangle-inflow.json
  muskingum-rt serve -addr :8080

HTTP:
  POST /api/coeffs  {"K":2,"X":0.2,"dt":1}
  POST /api/route   {"K":2,"X":0.2,"dt":1,"inflow":[10,20,30]}`)
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return 1
}
