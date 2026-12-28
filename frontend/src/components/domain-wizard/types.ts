import type {
	DomainToggles,
	HandlerConfigValue,
	HandlerType,
	HttpMethod,
	PathMatch,
	RewriteConfig,
} from "../../types/domain";

export type HandlerSelection = "none" | HandlerType;

export interface WizardPath {
	key: number;
	pathMatch: PathMatch;
	matchValue: string;
	methodMatch: HttpMethod[];
	handlerType: HandlerType;
	handlerConfig: HandlerConfigValue;
	rewrite: RewriteConfig | null;
	toggleOverrides: DomainToggles | null;
}

export interface WizardSubdomain {
	key: number;
	prefix: string;
	rule: {
		handlerType: HandlerSelection;
		handlerConfig: HandlerConfigValue;
		rewrite: RewriteConfig | null;
	};
	toggles: DomainToggles;
	paths: WizardPath[];
}

export interface WizardData {
	name: string;
	toggles: DomainToggles;
	rootRule: {
		handlerType: HandlerSelection;
		handlerConfig: HandlerConfigValue;
		rewrite: RewriteConfig | null;
	};
	subdomains: WizardSubdomain[];
	rootPaths: WizardPath[];
}
