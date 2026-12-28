import { useId, useRef, useState } from "react";
import { cn } from "../../cn";
import type { ReverseProxyConfig } from "../../types/domain";

interface LBEntry {
	id: number;
	value: string;
}

const strategyLabels: Record<ReverseProxyConfig["load_balancing"]["strategy"], string> = {
	round_robin: "Round Robin",
	weighted_round_robin: "Weighted Round Robin",
	first: "Failover (Primary/Backup)",
	least_conn: "Least Connections",
	random: "Random",
	ip_hash: "IP Hash",
	client_ip_hash: "Client IP Hash",
	uri_hash: "URI Hash",
	query: "Query Parameter",
	header: "Header Field",
	cookie: "Cookie",
};

export function LoadBalancerSection({
	config,
	onChange,
	disabled,
}: {
	config: ReverseProxyConfig;
	onChange: (patch: Partial<ReverseProxyConfig>) => void;
	disabled?: boolean;
}) {
	const idPrefix = useId();
	const lb = config.load_balancing;

	const allUpstreams = [config.upstream, ...lb.upstreams];
	const nextId = useRef(allUpstreams.length);
	const [entries, setEntries] = useState<LBEntry[]>(() =>
		allUpstreams.map((v, i) => ({ id: i, value: v })),
	);

	const prevAll = useRef(allUpstreams);
	if (
		allUpstreams.length !== prevAll.current.length ||
		allUpstreams.some((v, i) => v !== prevAll.current[i])
	) {
		const entryValues = entries.map((e) => e.value);
		if (
			allUpstreams.length !== entryValues.length ||
			allUpstreams.some((v, i) => v !== entryValues[i])
		) {
			const fresh = allUpstreams.map((v, i) => ({ id: nextId.current + i, value: v }));
			nextId.current += allUpstreams.length;
			setEntries(fresh);
		}
		prevAll.current = allUpstreams;
	}

	const isFailover = lb.strategy === "first";
	const isWeighted = lb.strategy === "weighted_round_robin";

	const weights = entries.map((_, i) => {
		const w = lb.weights?.[i];
		return w && w > 0 ? w : 1;
	});

	function commit(next: LBEntry[], nextWeights?: number[]) {
		setEntries(next);
		const values = next.map((e) => e.value);
		onChange({
			upstream: values[0] ?? "",
			load_balancing: {
				...lb,
				upstreams: values.slice(1),
				...(nextWeights ? { weights: nextWeights } : {}),
			},
		});
	}

	const keyField = lbKeyFields[lb.strategy];

	return (
		<div className="lb-config">
			<div className="form-field">
				<label htmlFor={`lb-strategy-${idPrefix}`}>Strategy</label>
				<select
					id={`lb-strategy-${idPrefix}`}
					value={lb.strategy}
					onChange={(e) =>
						onChange({
							load_balancing: {
								...lb,
								strategy: e.target.value as ReverseProxyConfig["load_balancing"]["strategy"],
							},
						})
					}
					disabled={disabled}
				>
					{(Object.keys(strategyLabels) as Array<keyof typeof strategyLabels>).map((key) => (
						<option key={key} value={key}>
							{strategyLabels[key]}
						</option>
					))}
				</select>
			</div>
			{keyField && (
				<div className="form-field">
					<label htmlFor={`lb-key-${idPrefix}`}>{keyField.label}</label>
					<input
						id={`lb-key-${idPrefix}`}
						type="text"
						placeholder={keyField.placeholder}
						maxLength={256}
						value={lb.key ?? ""}
						disabled={disabled}
						onChange={(e) => onChange({ load_balancing: { ...lb, key: e.target.value } })}
					/>
					{keyField.hint && <span className="form-hint">{keyField.hint}</span>}
				</div>
			)}
			{lb.strategy === "cookie" && (
				<div className="form-field">
					<label htmlFor={`lb-secret-${idPrefix}`}>Secret (optional)</label>
					<input
						id={`lb-secret-${idPrefix}`}
						type="text"
						placeholder="HMAC key to sign the cookie"
						maxLength={256}
						value={lb.secret ?? ""}
						disabled={disabled}
						onChange={(e) => onChange({ load_balancing: { ...lb, secret: e.target.value } })}
					/>
				</div>
			)}
			<div className="lb-upstreams">
				<span className="toggle-detail-heading">Upstreams</span>
				{entries.map((entry, i) => (
					<div
						className={cn("lb-upstream-row", isFailover && i > 0 && "lb-upstream-fallback")}
						key={`${idPrefix}-lbu-${entry.id}`}
					>
						{isFailover && (
							<span className={i === 0 ? "lb-primary-badge" : "lb-fallback-badge"}>
								{i === 0 ? "Primary" : `#${i}`}
							</span>
						)}
						{isWeighted && (
							<input
								type="number"
								className="lb-upstream-weight"
								min={1}
								max={9999}
								value={weights[i]}
								disabled={disabled}
								aria-label={`Weight for upstream ${i + 1}`}
								onChange={(e) => {
									const parsed = Number.parseInt(e.target.value, 10);
									const next = [...weights];
									next[i] = Number.isNaN(parsed) || parsed < 1 ? 1 : parsed;
									commit(entries, next);
								}}
							/>
						)}
						<input
							type="text"
							placeholder="localhost:3000"
							maxLength={260}
							value={entry.value}
							disabled={disabled}
							onChange={(e) => {
								const next = [...entries];
								next[i] = { ...entry, value: e.target.value };
								commit(next, isWeighted ? weights : undefined);
							}}
						/>
						{entries.length > 1 && (
							<button
								type="button"
								className="btn btn-ghost lb-upstream-remove"
								onClick={() =>
									commit(
										entries.filter((_, j) => j !== i),
										isWeighted ? weights.filter((_, j) => j !== i) : undefined,
									)
								}
								aria-label="Remove upstream"
								disabled={disabled}
							>
								&#x2715;
							</button>
						)}
					</div>
				))}
				<button
					type="button"
					className="btn btn-primary lb-add-upstream"
					onClick={() => {
						nextId.current += 1;
						commit(
							[...entries, { id: nextId.current, value: "" }],
							isWeighted ? [...weights, 1] : undefined,
						);
					}}
					disabled={disabled}
				>
					+ Add Upstream
				</button>
			</div>
		</div>
	);
}

const lbKeyFields: Partial<
	Record<
		ReverseProxyConfig["load_balancing"]["strategy"],
		{ label: string; placeholder: string; hint?: string }
	>
> = {
	query: {
		label: "Query Parameter",
		placeholder: "session",
		hint: "Requests with the same value for this query parameter go to the same upstream.",
	},
	header: {
		label: "Header Field",
		placeholder: "X-User-ID",
		hint: "Requests with the same value for this header go to the same upstream.",
	},
	cookie: {
		label: "Cookie Name",
		placeholder: "lb",
		hint: "Sticky sessions keyed on this cookie. Caddy sets it if absent.",
	},
};
