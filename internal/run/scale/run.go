package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/scale/`
const script = `
# START RUN OMIT
kubectl scale deployment web --replicas=3
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
