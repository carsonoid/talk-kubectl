package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-output/`
const script = `
# START RUN OMIT
# more columns
kubectl get pods -o wide

# just the names
kubectl get pods -o name

# pick out fields with jsonpath
kubectl get pods -o jsonpath='{.items[*].metadata.name}'
echo

# build your own table
kubectl get pods -o custom-columns=NAME:.metadata.name,NODE:.spec.nodeName,IP:.status.podIP

# the full object
kubectl get deployment web -o yaml
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
