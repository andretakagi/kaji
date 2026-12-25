import { useState } from "react";
import { cn } from "../../cn";
import type { HeaderDownConfig, HeaderUpConfig } from "../../types/api";
import {
	builtinHeaderDownKeys,
	builtinHeaderUpKeys,
	defaultHeaderDownBuiltins,
	defaultHeaderUpBuiltins,
	expandBasicHeaderDownToAdvanced,
	expandBasicHeaderUpToAdvanced,
} from "../../utils/headerDefaults";
import { HeaderDownBasic } from "../HeaderDownBasic";
import { HeadersAdvanced } from "../HeadersAdvanced";
import { HeaderUpBasic } from "../HeaderUpBasic";
import { Toggle } from "../Toggle";
import { ToggleItem } from "../ToggleGrid";

function hasAdvancedHeaderUpCustomizations(config: HeaderUpConfig): boolean {
	return config.builtin.length > 0 || config.custom.length > 0;
}

function hasAdvancedHeaderDownCustomizations(config: HeaderDownConfig): boolean {
	return config.builtin.length > 0 || config.custom.length > 0;
}

export function HeaderUpSection({
	config,
	onChange,
	disabled,
}: {
	config: HeaderUpConfig;
	onChange: (config: HeaderUpConfig) => void;
	disabled?: boolean;
}) {
	const [advanced, setAdvanced] = useState(false);

	function update(patch: Partial<HeaderUpConfig>) {
		onChange({ ...config, ...patch });
	}

	return (
		<div className={cn("toggle-group", config.enabled && "toggle-group-open")}>
			<ToggleItem
				label="Header Up"
				description="Modify headers sent to upstream"
				checked={config.enabled}
				onChange={(v) => update({ enabled: v })}
				disabled={disabled}
			/>
			{config.enabled && (
				<div className={cn("toggle-detail", disabled && "toggle-detail-disabled")}>
					<div className="headers-mode-switch">
						<Toggle
							options={["basic", "advanced"] as const}
							value={advanced ? "advanced" : "basic"}
							onChange={(v: "basic" | "advanced") => setAdvanced(v === "advanced")}
							disabled={disabled}
						/>
					</div>
					{advanced ? (
						<HeadersAdvanced
							builtin={config.builtin}
							custom={config.custom}
							builtinKeySet={builtinHeaderUpKeys}
							defaultBuiltins={defaultHeaderUpBuiltins}
							operations={["set", "add", "delete", "replace"]}
							onBuiltinChange={(builtin) => update({ builtin })}
							onCustomChange={(custom) => update({ custom })}
							expandFromToggles={() => expandBasicHeaderUpToAdvanced(config)}
						/>
					) : (
						<>
							{hasAdvancedHeaderUpCustomizations(config) && (
								<span className="headers-advanced-warning">
									Advanced customizations exist. Saving in basic mode will reset headers to
									defaults. Switch to advanced mode to view them.
								</span>
							)}
							<HeaderUpBasic config={config} onChange={onChange} />
						</>
					)}
				</div>
			)}
		</div>
	);
}

export function HeaderDownSection({
	config,
	onChange,
	disabled,
}: {
	config: HeaderDownConfig;
	onChange: (config: HeaderDownConfig) => void;
	disabled?: boolean;
}) {
	const [advanced, setAdvanced] = useState(false);

	function update(patch: Partial<HeaderDownConfig>) {
		onChange({ ...config, ...patch });
	}

	return (
		<div className={cn("toggle-group", config.enabled && "toggle-group-open")}>
			<ToggleItem
				label="Header Down"
				description="Modify headers received from upstream"
				checked={config.enabled}
				onChange={(v) => update({ enabled: v })}
				disabled={disabled}
			/>
			{config.enabled && (
				<div className={cn("toggle-detail", disabled && "toggle-detail-disabled")}>
					<div className="headers-mode-switch">
						<Toggle
							options={["basic", "advanced"] as const}
							value={advanced ? "advanced" : "basic"}
							onChange={(v: "basic" | "advanced") => setAdvanced(v === "advanced")}
							disabled={disabled}
						/>
					</div>
					{advanced ? (
						<HeadersAdvanced
							builtin={config.builtin}
							custom={config.custom}
							builtinKeySet={builtinHeaderDownKeys}
							defaultBuiltins={defaultHeaderDownBuiltins}
							operations={["set", "add", "delete"]}
							deferred={config.deferred}
							onDeferredChange={(v) => update({ deferred: v })}
							onBuiltinChange={(builtin) => update({ builtin })}
							onCustomChange={(custom) => update({ custom })}
							expandFromToggles={() => expandBasicHeaderDownToAdvanced(config)}
						/>
					) : (
						<>
							{hasAdvancedHeaderDownCustomizations(config) && (
								<span className="headers-advanced-warning">
									Advanced customizations exist. Saving in basic mode will reset headers to
									defaults. Switch to advanced mode to view them.
								</span>
							)}
							<HeaderDownBasic config={config} onChange={onChange} />
						</>
					)}
				</div>
			)}
		</div>
	);
}
