import type {
	CreateDomainFullRequest,
	CreatePathRequest,
	CreateSubdomainRequest,
	HandlerConfigValue,
	UpdateRuleRequest,
} from "../../types/domain";
import type { HandlerSelection, WizardData, WizardPath } from "./types";

function buildRule(
	handlerType: HandlerSelection,
	handlerConfig: HandlerConfigValue,
): UpdateRuleRequest {
	return handlerType === "none"
		? { handler_type: "none", handler_config: {}, advanced_headers: false }
		: { handler_type: handlerType, handler_config: handlerConfig, advanced_headers: false };
}

function buildPath(p: WizardPath): CreatePathRequest {
	return {
		path_match: p.pathMatch,
		match_value: p.matchValue,
		method_match: p.methodMatch.length > 0 ? p.methodMatch : undefined,
		rule: { handler_type: p.handlerType, handler_config: p.handlerConfig, advanced_headers: false },
		toggle_overrides: p.toggleOverrides,
	};
}

export function buildCreateRequest(data: WizardData): CreateDomainFullRequest {
	return {
		name: data.name.trim(),
		toggles: data.toggles,
		rule: buildRule(data.rootRule.handlerType, data.rootRule.handlerConfig),
		subdomains: data.subdomains.map<CreateSubdomainRequest>((s) => ({
			name: s.prefix,
			rule: buildRule(s.rule.handlerType, s.rule.handlerConfig),
			toggles: s.toggles,
			paths: s.paths.map(buildPath),
		})),
		paths: data.rootPaths.map(buildPath),
	};
}
