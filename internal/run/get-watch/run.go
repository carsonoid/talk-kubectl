package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-watch/`
const script = `
# START RUN OMIT
# delete a pod in a few seconds so there is something to watch
(sleep 3; kubectl delete $(kubectl get pod -l app=web -o name | head -1) --wait=false) &

# --watch streams changes until stopped, so stop it after 15 seconds
timeout 15 kubectl get pods -l app=web --watch || true
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
