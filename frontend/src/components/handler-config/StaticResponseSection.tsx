import { useId, useRef, useState } from "react";
import type { StaticResponseConfig } from "../../types/domain";
import { ToggleItem } from "../ToggleGrid";

interface HeaderEntry {
	id: number;
	key: string;
	value: string;
}

export function StaticResponseSection({
	config,
	onChange,
	disabled,
}: {
	config: StaticResponseConfig;
	onChange: (config: StaticResponseConfig) => void;
	disabled?: boolean;
}) {
	const idPrefix = useId();
	const nextId = useRef(Object.keys(config.headers).length);
	const [headerEntries, setHeaderEntries] = useState<HeaderEntry[]>(() =>
		Object.entries(config.headers).map(([k, v], i) => ({
			id: i,
			key: k,
			value: v[0] ?? "",
		})),
	);

	function update(patch: Partial<StaticResponseConfig>) {
		onChange({ ...config, ...patch });
	}

	function syncHeaders(next: HeaderEntry[]) {
		setHeaderEntries(next);
		const headers: Record<string, string[]> = {};
		for (const entry of next) {
			if (entry.key) {
				headers[entry.key] = [entry.value];
			}
		}
		update({ headers });
	}

	return (
		<div className="handler-config">
			<ToggleItem
				label="Close Connection"
				description="Immediately close without sending a response"
				checked={config.close}
				onChange={(v) => update({ close: v })}
				disabled={disabled}
			/>
			{!config.close && (
				<>
					<div className="form-field">
						<label htmlFor={`${idPrefix}-status`}>Status Code</label>
						<input
							id={`${idPrefix}-status`}
							type="text"
							placeholder="200"
							value={config.status_code}
							onChange={(e) =>
								update({ status_code: e.target.value.replace(/\D/g, "").slice(0, 3) })
							}
							maxLength={3}
							disabled={disabled}
						/>
					</div>
					<div className="form-field">
						<label htmlFor={`${idPrefix}-body`}>Body</label>
						<textarea
							id={`${idPrefix}-body`}
							placeholder="Response body"
							rows={4}
							value={config.body}
							onChange={(e) => update({ body: e.target.value })}
							disabled={disabled}
						/>
					</div>
					<div className="handler-static-headers">
						<span className="toggle-detail-heading">Response Headers</span>
						{headerEntries.map((entry, i) => (
							<div className="lb-upstream-row" key={`${idPrefix}-sh-${entry.id}`}>
								<input
									type="text"
									placeholder="Header name"
									value={entry.key}
									maxLength={256}
									disabled={disabled}
									onChange={(e) => {
										const next = [...headerEntries];
										next[i] = { ...entry, key: e.target.value };
										syncHeaders(next);
									}}
								/>
								<input
									type="text"
									placeholder="Value"
									value={entry.value}
									maxLength={1024}
									disabled={disabled}
									onChange={(e) => {
										const next = [...headerEntries];
										next[i] = { ...entry, value: e.target.value };
										syncHeaders(next);
									}}
								/>
								<button
									type="button"
									className="btn btn-ghost lb-upstream-remove"
									onClick={() => syncHeaders(headerEntries.filter((_, j) => j !== i))}
									aria-label="Remove header"
									disabled={disabled}
								>
									&#x2715;
								</button>
							</div>
						))}
						<button
							type="button"
							className="btn btn-primary handler-add-btn"
							onClick={() => {
								nextId.current += 1;
								syncHeaders([...headerEntries, { id: nextId.current, key: "", value: "" }]);
							}}
							disabled={disabled}
						>
							+ Add Header
						</button>
					</div>
				</>
			)}
		</div>
	);
}
