package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/autoscale/`
const script = `
# START RUN OMIT
kubectl autoscale deployment web --min=2 --max=5 --cpu-percent=80
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
