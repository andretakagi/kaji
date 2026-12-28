import { useId, useState } from "react";
import { cn } from "../../cn";
import type { ReverseProxyConfig } from "../../types/domain";
import { Toggle } from "../Toggle";
import { ToggleItem } from "../ToggleGrid";
import { HeaderDownSection, HeaderUpSection } from "./HeaderSections";
import { HealthCheckSection } from "./HealthCheckSection";
import { LoadBalancerSection } from "./LoadBalancerSection";

export function ReverseProxySection({
	config,
	onChange,
	disabled,
}: {
	config: ReverseProxyConfig;
	onChange: (config: ReverseProxyConfig) => void;
	disabled?: boolean;
}) {
	const idPrefix = useId();
	const rpConfig = config;
	const update = (patch: Partial<ReverseProxyConfig>) => {
		onChange({ ...rpConfig, ...patch });
	};
	return (
		<div className="handler-config">
			<div className="form-field">
				<label htmlFor={`${idPrefix}-mode`}>Upstream Mode</label>
				<Toggle
					id={`${idPrefix}-mode`}
					options={
						[
							{ value: "single", label: "Single Upstream" },
							{ value: "load_balancer", label: "Load Balancer" },
						] as const
					}
					value={rpConfig.load_balancing.enabled ? "load_balancer" : "single"}
					onChange={(v: "single" | "load_balancer") => {
						if (v === "single") {
							update({
								load_balancing: {
									...rpConfig.load_balancing,
									enabled: false,
									upstreams: [],
								},
							});
						} else {
							update({
								load_balancing: {
									...rpConfig.load_balancing,
									enabled: true,
								},
							});
						}
					}}
					disabled={disabled}
				/>
			</div>
			{rpConfig.load_balancing.enabled ? (
				<LoadBalancerSection config={rpConfig} onChange={update} disabled={disabled} />
			) : (
				<div className="form-field">
					<label htmlFor={`${idPrefix}-upstream`}>Upstream</label>
					<input
						id={`${idPrefix}-upstream`}
						type="text"
						placeholder="localhost:3000"
						value={rpConfig.upstream}
						onChange={(e) => update({ upstream: e.target.value })}
						maxLength={260}
						required
						disabled={disabled}
					/>
				</div>
			)}
			<ToggleItem
				label="TLS Skip Verify"
				description="Skip TLS certificate verification for upstream"
				checked={rpConfig.tls_skip_verify}
				onChange={(v) => update({ tls_skip_verify: v })}
				disabled={disabled}
			/>
			<ToggleItem
				label="WebSocket Passthrough"
				description="Enable WebSocket passthrough to upstream"
				checked={rpConfig.websocket_passthrough}
				onChange={(v) => update({ websocket_passthrough: v })}
				disabled={disabled}
			/>
			<HealthCheckSection
				config={rpConfig.health_checks}
				onChange={(hc) => update({ health_checks: hc })}
				disabled={disabled}
			/>
			<PathPrefixToggle
				label="Strip Path Prefix"
				description="Remove a prefix from the request path before forwarding"
				placeholder="/app"
				value={rpConfig.strip_path_prefix}
				onChange={(v) => update({ strip_path_prefix: v })}
				disabled={disabled}
			/>
			<PathPrefixToggle
				label="Prepend Path Prefix"
				description="Add a prefix to the request path before forwarding"
				placeholder="/v2"
				value={rpConfig.prepend_path_prefix}
				onChange={(v) => update({ prepend_path_prefix: v })}
				disabled={disabled}
			/>
			<HeaderUpSection
				config={rpConfig.header_up}
				onChange={(hu) => update({ header_up: hu })}
				disabled={disabled}
			/>
			<HeaderDownSection
				config={rpConfig.header_down}
				onChange={(hd) => update({ header_down: hd })}
				disabled={disabled}
			/>
		</div>
	);
}

function PathPrefixToggle({
	label,
	description,
	placeholder,
	value,
	onChange,
	disabled,
}: {
	label: string;
	description: string;
	placeholder: string;
	value: string;
	onChange: (value: string) => void;
	disabled?: boolean;
}) {
	const [expanded, setExpanded] = useState(value !== "");

	return (
		<div className={cn("toggle-group", expanded && "toggle-group-open")}>
			<ToggleItem
				label={label}
				description={description}
				checked={expanded}
				onChange={(v) => {
					setExpanded(v);
					if (!v) onChange("");
				}}
				disabled={disabled}
			/>
			{expanded && (
				<div className={cn("toggle-detail", disabled && "toggle-detail-disabled")}>
					<input
						type="text"
						placeholder={placeholder}
						value={value}
						onChange={(e) => onChange(e.target.value)}
						maxLength={260}
						disabled={disabled}
					/>
				</div>
			)}
		</div>
	);
}
