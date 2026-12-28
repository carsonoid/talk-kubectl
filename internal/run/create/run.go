package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/create/`
const script = `
# START RUN OMIT
kubectl create deployment web --image=nginx
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
