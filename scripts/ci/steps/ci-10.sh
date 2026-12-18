#!/bin/bash
namespace=fitness-platform-production
kubectl get pods -n "$namespace" -l 'app in (gateway,user-service)' -o wide || true
kubectl get pods -n "$namespace" -l app=user-service \
	-o jsonpath='{range .items[*]}{.metadata.name}{" restarts="}{.status.containerStatuses[0].restartCount}{" last_termination="}{.status.containerStatuses[0].lastState.terminated.reason}{" exit="}{.status.containerStatuses[0].lastState.terminated.exitCode}{"\n"}{end}' || true
kubectl get events -n "$namespace" --field-selector type=Warning --sort-by=.lastTimestamp | tail -30 || true

print_auth_events() {
	local pod="$1"
	shift
	local logs
	if ! logs=$(kubectl logs -n "$namespace" "$pod" --all-containers=true --since=15m --tail=1000 "$@" 2>/dev/null); then
		return 0
	fi
	printf '%s\n' "$logs" | jq -Rrc '
    try fromjson catch empty
    | select(
        ((.message // "") | test("^(Register|Login)"))
        or (
          ((.level // "") | ascii_downcase) == "error"
          and ((.message // "") | test("user|email|register|login"; "i"))
        )
      )
    | {
        timestamp,
        level,
        message,
        http_code,
        grpc_code: (try (.error | capture("code = (?<code>[^ ]+)").code) catch null),
        error: (
          if (.level // "") == "error" then
            ((.error // "") | tostring
              | gsub("[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}"; "[redacted-email]")
              | gsub("(?i)(password|token|secret)[=: ]+[^ ,;]+"; "[redacted]")
              | gsub("(?i)bearer [^ ,;]+"; "Bearer [redacted]")
              | .[0:300])
          else null end
        )
      }
  '
}

for app in gateway user-service; do
	while IFS= read -r pod; do
		[[ -n "$pod" ]] || continue
		echo "Auth events from $pod (current container):"
		print_auth_events "$pod"
		echo "Auth events from $pod (previous container, if any):"
		print_auth_events "$pod" --previous
	done < <(kubectl get pods -n "$namespace" -l "app=$app" -o name)
done

for d in biometric-service data-processor device-aggregator ml-generator open-wearables; do
	echo "=== $d: errors ==="
	kubectl -n "$namespace" logs "deploy/$d" --tail=200 --all-containers 2>/dev/null \
		| grep -iE 'error|panic|pq:|sqlstate|refused|timeout|OOM' || echo "(clean)"
	echo "=== $d: restarts ==="
	kubectl -n "$namespace" get pods -l "app=$d" \
		-o custom-columns='NAME:.metadata.name,READY:.status.containerStatuses[0].ready,RESTARTS:.status.containerStatuses[0].restartCount,REASON:.status.containerStatuses[0].lastState.terminated.reason'
done
