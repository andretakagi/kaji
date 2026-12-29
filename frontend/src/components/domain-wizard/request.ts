import type {
	CreateDomainFullRequest,
	CreatePathRequest,
	CreateSubdomainRequest,
	HandlerConfigValue,
	RewriteConfig,
	UpdateRuleRequest,
} from "../../types/domain";
import { rewriteForHandler } from "../../types/domain";
import type { HandlerSelection, WizardData, WizardPath } from "./types";

function buildRule(
	handlerType: HandlerSelection,
	handlerConfig: HandlerConfigValue,
	rewrite: RewriteConfig | null,
): UpdateRuleRequest {
	return handlerType === "none"
		? { handler_type: "none", handler_config: {}, advanced_headers: false }
		: {
				handler_type: handlerType,
				handler_config: handlerConfig,
				advanced_headers: false,
				rewrite: rewriteForHandler(handlerType, rewrite),
			};
}

function buildPath(p: WizardPath): CreatePathRequest {
	return {
		path_match: p.pathMatch,
		match_value: p.matchValue,
		method_match: p.methodMatch.length > 0 ? p.methodMatch : undefined,
		rule: buildRule(p.handlerType, p.handlerConfig, p.rewrite),
		toggle_overrides: p.toggleOverrides,
	};
}

export function buildCreateRequest(data: WizardData): CreateDomainFullRequest {
	return {
		certificate_source: data.certificateSource,
		name: data.name.trim(),
		toggles: data.toggles,
		rule: buildRule(data.rootRule.handlerType, data.rootRule.handlerConfig, data.rootRule.rewrite),
		subdomains: data.subdomains.map<CreateSubdomainRequest>((s) => ({
			certificate_source: s.certificateSource,
			name: s.prefix,
			rule: buildRule(s.rule.handlerType, s.rule.handlerConfig, s.rule.rewrite),
			toggles: s.toggles,
			paths: s.paths.map(buildPath),
		})),
		paths: data.rootPaths.map(buildPath),
	};
}
