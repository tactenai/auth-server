#!/bin/sh
# One-shot setup, safe to repeat: creates the first platform admin, and the
# service account of each deployed service whose secret is set. A deployment
# sets only the secrets of what it runs. A runtime in clients.yaml with no
# account stops auth-server from starting, so a missing secret still shows. An
# existing admin or service is left as it is, so changing a secret here rotates
# nothing.
set -eu

authctl bootstrap --if-empty \
	--username="$AUTH_SETUP_ADMIN" \
	--tenant-id="$AUTH_SETUP_TENANT_ID" \
	--tenant-name="$AUTH_SETUP_TENANT_NAME"

# service <name> <secret>: adds the account when the secret is set.
service() {
	if [ -n "$2" ]; then
		AUTHCTL_SERVICE_SECRET="$2" authctl service-add --if-missing --name="$1"
	fi
}
service t10-livekit-agent "${LIVEKIT_AGENT_SECRET:-}"
service agent-pi "${AGENT_PI_SECRET:-}"
service agent-ti "${AGENT_TI_SECRET:-}"
service t10-collab "${T10_COLLAB_SECRET:-}"
service t10-knowledge "${T10_KNOWLEDGE_SECRET:-}"
service t10-memory "${T10_MEMORY_SECRET:-}"
service ai-gateway "${AI_GATEWAY_SECRET:-}"
service ai-gateway-tools "${AI_GATEWAY_TOOLS_SECRET:-}"
service ai-gateway-llm "${AI_GATEWAY_LLM_SECRET:-}"
service t10-automations "${T10_AUTOMATIONS_SECRET:-}"
service t10-runner "${T10_RUNNER_SECRET:-}"
service t10-sessions "${T10_SESSIONS_SECRET:-}"
# t10-sandbox reads t10-sessions' and t10-agent-control's feeds as itself.
service t10-sandbox "${T10_SANDBOX_SECRET:-}"
# t10-agent-control lists ai-gateway-llm's providers and checks a tenant's model
# key before storing it, as itself: the gateway's model_keys.checkers names it.
service t10-agent-control "${T10_AGENT_CONTROL_SECRET:-}"
# The platform console reads audit records (model calls, tool calls, sandbox
# runs) as itself: services name it in their audit readers lists. Its secret
# can be its sign-in client secret.
service t10-console "${T10_CONSOLE_SECRET:-}"
# The t10-ops add-on: t10-ops reads the SRE agent's grant chains and services'
# audit records, and agent-sre makes the grants. Both only where the add-on is
# installed.
service t10-ops "${T10_OPS_SECRET:-}"
service agent-sre "${AGENT_SRE_SECRET:-}"
