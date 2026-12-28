import { useId, useState } from "react";
import type { ErrorConfig } from "../../types/domain";

const errorStatusOptions = [
	{ value: "403", label: "403 - Forbidden" },
	{ value: "404", label: "404 - Not Found" },
	{ value: "410", label: "410 - Gone" },
	{ value: "500", label: "500 - Internal Server Error" },
	{ value: "502", label: "502 - Bad Gateway" },
	{ value: "503", label: "503 - Service Unavailable" },
	{ value: "custom", label: "Custom..." },
];

export function ErrorSection({
	config,
	onChange,
	disabled,
}: {
	config: ErrorConfig;
	onChange: (config: ErrorConfig) => void;
	disabled?: boolean;
}) {
	const idPrefix = useId();
	const [customMode, setCustomMode] = useState(
		() => !errorStatusOptions.some((o) => o.value === config.status_code),
	);

	function update(patch: Partial<ErrorConfig>) {
		onChange({ ...config, ...patch });
	}

	return (
		<div className="handler-config">
			<div className="form-field">
				<label htmlFor={`${idPrefix}-status`}>Status Code</label>
				{customMode ? (
					<div className="redirect-status-custom">
						<input
							id={`${idPrefix}-status`}
							type="text"
							placeholder="404"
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
								update({ status_code: "404" });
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
							errorStatusOptions.some((o) => o.value === config.status_code)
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
						{errorStatusOptions.map((o) => (
							<option key={o.value} value={o.value}>
								{o.label}
							</option>
						))}
					</select>
				)}
			</div>
			<div className="form-field">
				<label htmlFor={`${idPrefix}-message`}>Message</label>
				<input
					id={`${idPrefix}-message`}
					type="text"
					placeholder="Optional - available as {http.error.message} in error page bodies"
					value={config.message}
					onChange={(e) => update({ message: e.target.value })}
					maxLength={1024}
					disabled={disabled}
				/>
			</div>
		</div>
	);
}
