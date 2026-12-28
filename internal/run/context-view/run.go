package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/context-view/`

// displayScript is not shown on the slide. It wraps kubectl so the kubeconfig sections print in separate colors:
// clusters are cyan, contexts are yellow and users are green. Tracing is paused so the awk program is not echoed.
const displayScript = `
kubectl() {
  { set +x; } 2>/dev/null
  command kubectl "$@" | awk '
    BEGIN {
      color["clusters"] = "\033[36m"
      color["contexts"] = "\033[33m"
      color["users"]    = "\033[32m"
      reset = "\033[0m"
    }
    /^[a-zA-Z-]+:/ {
      key = $0
      sub(/:.*/, "", key)
      current = (key in color) ? color[key] : ""
    }
    {
      if (current != "") print current $0 reset
      else print $0
    }
  '
  { set -x; } 2>/dev/null
}
`

// script is the part shown on the slide
const script = `
# START RUN OMIT
# show the merged kubeconfig (secrets are redacted, coloring is manual for display purposes)
kubectl config view
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, displayScript+script)
	if err != nil {
		panic(err)
	}
}
