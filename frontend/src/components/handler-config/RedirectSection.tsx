import { useId, useState } from "react";
import type { RedirectConfig } from "../../types/domain";
import { ToggleItem } from "../ToggleGrid";

const redirectStatusOptions = [
	{ value: "301", label: "301 - Permanent Redirect" },
	{ value: "302", label: "302 - Found (Temporary)" },
	{ value: "303", label: "303 - See Other" },
	{ value: "307", label: "307 - Temporary Redirect" },
	{ value: "308", label: "308 - Permanent Redirect (Strict)" },
	{ value: "custom", label: "Custom..." },
];

function redirectPlaceholder(domain: string | undefined): string {
	if (!domain) return "https://example.com or /new-path";
	const parts = domain.split(".");
	parts[0] = `new-${parts[0]}`;
	return `https://${parts.join(".")}`;
}

export function RedirectSection({
	config,
	onChange,
	disabled,
	domain,
}: {
	config: RedirectConfig;
	onChange: (config: RedirectConfig) => void;
	disabled?: boolean;
	domain?: string;
}) {
	const idPrefix = useId();
	const [customMode, setCustomMode] = useState(
		() => !redirectStatusOptions.some((o) => o.value === config.status_code),
	);

	function update(patch: Partial<RedirectConfig>) {
		onChange({ ...config, ...patch });
	}

	const statusCode = Number.parseInt(config.status_code, 10);
	const showWarning =
		config.status_code !== "" &&
		!Number.isNaN(statusCode) &&
		(statusCode < 300 || statusCode > 399);

	return (
		<div className="handler-config">
			<div className="form-field">
				<label htmlFor={`${idPrefix}-target`}>Target URL</label>
				<input
					id={`${idPrefix}-target`}
					type="text"
					placeholder={redirectPlaceholder(domain)}
					value={config.target_url}
					onChange={(e) => update({ target_url: e.target.value })}
					maxLength={2048}
					required
					disabled={disabled}
				/>
			</div>
			<div className="form-field">
				<label htmlFor={`${idPrefix}-status`}>Status Code</label>
				{customMode ? (
					<div className="redirect-status-custom">
						<input
							id={`${idPrefix}-status`}
							type="text"
							placeholder="301"
							value={config.status_code}
							onChange={(e) =>
								update({ status_code: e.target.value.replace(/\D/g, "").slice(0, 3) })
							}
							maxLength={3}
							disabled={disabled}
						/>
						<button
							type="button"
							className="btn btn-ghost"
							onClick={() => {
								setCustomMode(false);
								update({ status_code: "301" });
							}}
							disabled={disabled}
						>
							Presets
						</button>
					</div>
				) : (
					<select
						id={`${idPrefix}-status`}
						value={
							redirectStatusOptions.some((o) => o.value === config.status_code)
								? config.status_code
								: "custom"
						}
						onChange={(e) => {
							if (e.target.value === "custom") {
								setCustomMode(true);
								update({ status_code: "" });
							} else {
								update({ status_code: e.target.value });
							}
						}}
						disabled={disabled}
					>
						{redirectStatusOptions.map((o) => (
							<option key={o.value} value={o.value}>
								{o.label}
							</option>
						))}
					</select>
				)}
				{showWarning && (
					<span className="field-hint field-hint-warn">
						Non-3xx status codes may not trigger a browser redirect.
					</span>
				)}
			</div>
			<ToggleItem
				label="Preserve Path"
				description="Appends the original request path and query string to the target URL"
				checked={config.preserve_path}
				onChange={(v) => update({ preserve_path: v })}
				disabled={disabled}
			/>
		</div>
	);
}
