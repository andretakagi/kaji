import { useId } from "react";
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
