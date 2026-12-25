import type {
	ErrorConfig,
	FileServerConfig,
	HandlerConfigValue,
	HandlerType,
	RedirectConfig,
	ReverseProxyConfig,
	RuleHandlerType,
	StaticResponseConfig,
} from "../types/domain";
import { ErrorSection } from "./handler-config/ErrorSection";
import { FileServerSection } from "./handler-config/FileServerSection";
import { RedirectSection } from "./handler-config/RedirectSection";
import { ReverseProxySection } from "./handler-config/ReverseProxySection";
import { StaticResponseSection } from "./handler-config/StaticResponseSection";

interface Props {
	type: HandlerType;
	config: HandlerConfigValue;
	onChange: (config: HandlerConfigValue) => void;
	disabled?: boolean;
	domain?: string;
}

export default function HandlerConfig({ type, config, onChange, disabled, domain }: Props) {
	switch (type) {
		case "reverse_proxy":
			return (
				<ReverseProxySection
					config={config as ReverseProxyConfig}
					onChange={onChange}
					disabled={disabled}
				/>
			);
		case "static_response":
			return (
				<StaticResponseSection
					config={config as StaticResponseConfig}
					onChange={onChange}
					disabled={disabled}
				/>
			);
		case "redirect":
			return (
				<RedirectSection
					config={config as RedirectConfig}
					onChange={onChange}
					disabled={disabled}
					domain={domain}
				/>
			);
		case "file_server":
			return (
				<FileServerSection
					config={config as FileServerConfig}
					onChange={onChange}
					disabled={disabled}
				/>
			);
		case "error":
			return (
				<ErrorSection config={config as ErrorConfig} onChange={onChange} disabled={disabled} />
			);
		case "" as HandlerType:
			return null;
		default:
			return (
				<div className="alert-warning" role="status">
					This handler type is not yet supported.
				</div>
			);
	}
}

export function handlerSummary(type: RuleHandlerType, config: HandlerConfigValue): string {
	switch (type) {
		case "none":
			return "";
		case "reverse_proxy": {
			const rp = config as ReverseProxyConfig;
			const parts: string[] = [];
			if (rp.load_balancing.enabled) {
				const total = 1 + rp.load_balancing.upstreams.length;
				parts.push(`LB: ${rp.load_balancing.strategy.replace(/_/g, " ")} (${total})`);
			} else {
				parts.push(rp.upstream);
			}
			if (rp.tls_skip_verify) parts.push("TLS skip");
			if (rp.websocket_passthrough) parts.push("WS");
			return parts.join(" / ");
		}
		case "static_response": {
			const sr = config as StaticResponseConfig;
			if (sr.close) return "Close connection";
			return "Static response";
		}
		case "redirect": {
			const rd = config as RedirectConfig;
			const target = rd.target_url || "...";
			const suffix = rd.preserve_path ? " (+ path)" : "";
			return `${rd.status_code} -> ${target}${suffix}`;
		}
		case "file_server": {
			const fs = config as FileServerConfig;
			const parts: string[] = [fs.root || "..."];
			if (fs.browse) parts.push("browse");
			return parts.join(" / ");
		}
		case "error": {
			const err = config as ErrorConfig;
			return `Error ${err.status_code || "..."}`;
		}
		default:
			return "Not yet supported";
	}
}
