import { useId, useRef, useState } from "react";
import { cn } from "../../cn";
import type {
	PathRegexpRule,
	QueryOp,
	QueryOperation,
	RewriteConfig,
	RewritePathMode,
} from "../../types/domain";
import { defaultRewriteConfig } from "../../types/domain";
import { PathPrefixControl } from "../PathPrefixControl";
import { Toggle } from "../Toggle";
import { ToggleItem } from "../ToggleGrid";

const pathModeOptions = [
	{ value: "", label: "Unchanged" },
	{ value: "prefix", label: "Prefix" },
	{ value: "regex", label: "Regex" },
	{ value: "set", label: "Replace" },
] as const;

const queryOps: QueryOp[] = ["set", "add", "rename", "delete"];

const valuePlaceholder: Record<QueryOp, string> = {
	set: "value",
	add: "value",
	rename: "new name",
	delete: "",
};

// Stable React keys for a list edited by index.
function useRowKeys(length: number) {
	const next = useRef(0);
	const [keys, setKeys] = useState<number[]>(() => Array.from({ length }, () => next.current++));
	let current = keys;
	if (keys.length !== length) {
		current = Array.from({ length }, (_, i) => keys[i] ?? next.current++);
		setKeys(current);
	}
	return {
		keys: current,
		add: () => setKeys([...current, next.current++]),
		remove: (index: number) => setKeys(current.filter((_, i) => i !== index)),
	};
}

export function RewriteSection({
	value,
	onChange,
	disabled,
	prefix,
}: {
	value: RewriteConfig | null | undefined;
	onChange: (value: RewriteConfig | null) => void;
	disabled?: boolean;
	prefix?: string;
}) {
	const idPrefix = useId();
	const enabled = !!value;

	return (
		<>
			{prefix && (
				<PathPrefixControl
					prefix={prefix}
					value={value}
					onChange={onChange}
					rewriteId={idPrefix}
					disabled={disabled}
				/>
			)}
			<div
				id={idPrefix}
				tabIndex={-1}
				className={cn("toggle-group", enabled && "toggle-group-open")}
			>
				<ToggleItem
					label="URI Rewrite"
					description="Change the request path or query before the handler runs"
					checked={enabled}
					onChange={(v) => onChange(v ? { ...defaultRewriteConfig } : null)}
					disabled={disabled}
				/>
				{value && (
					<div className={cn("toggle-detail", disabled && "toggle-detail-disabled")}>
						<span className="toggle-detail-heading">Path</span>
						<Toggle<RewritePathMode>
							options={pathModeOptions}
							value={value.path_mode}
							onChange={(path_mode) => onChange({ ...value, path_mode })}
							disabled={disabled}
							aria-label="Path rewrite"
						/>
						<PathModeFields
							value={value}
							onChange={onChange}
							disabled={disabled}
							idPrefix={idPrefix}
						/>

						<span className="toggle-detail-heading rewrite-query-heading">Query</span>
						<QueryOperations
							ops={value.query}
							onChange={(query) => onChange({ ...value, query })}
							disabled={disabled}
						/>
					</div>
				)}
			</div>
		</>
	);
}

function PathModeFields({
	value,
	onChange,
	disabled,
	idPrefix,
}: {
	value: RewriteConfig;
	onChange: (value: RewriteConfig) => void;
	disabled?: boolean;
	idPrefix: string;
}) {
	switch (value.path_mode) {
		case "prefix":
			return (
				<div className="form-row">
					<div className="form-field">
						<label htmlFor={`${idPrefix}-strip`}>Strip prefix</label>
						<input
							id={`${idPrefix}-strip`}
							type="text"
							placeholder="/app"
							value={value.strip_path_prefix}
							onChange={(e) => onChange({ ...value, strip_path_prefix: e.target.value })}
							maxLength={260}
							disabled={disabled}
						/>
					</div>
					<div className="form-field">
						<label htmlFor={`${idPrefix}-prepend`}>Prepend prefix</label>
						<input
							id={`${idPrefix}-prepend`}
							type="text"
							placeholder="/v2"
							value={value.prepend_path_prefix}
							onChange={(e) => onChange({ ...value, prepend_path_prefix: e.target.value })}
							maxLength={260}
							disabled={disabled}
						/>
					</div>
				</div>
			);
		case "regex":
			return (
				<RegexRules
					rules={value.path_regexp}
					onChange={(path_regexp) => onChange({ ...value, path_regexp })}
					disabled={disabled}
				/>
			);
		case "set":
			return (
				<div className="form-field">
					<label htmlFor={`${idPrefix}-set`}>New path</label>
					<input
						id={`${idPrefix}-set`}
						type="text"
						placeholder="/index.html"
						value={value.set_path}
						onChange={(e) => onChange({ ...value, set_path: e.target.value })}
						maxLength={2048}
						disabled={disabled}
					/>
					<span className="rewrite-hint">
						Replaces the whole path. Placeholders like {"{http.request.uri.path}"} work here.
					</span>
				</div>
			);
		default:
			return null;
	}
}

function RegexRules({
	rules,
	onChange,
	disabled,
}: {
	rules: PathRegexpRule[];
	onChange: (rules: PathRegexpRule[]) => void;
	disabled?: boolean;
}) {
	const rows = useRowKeys(rules.length);

	const update = (index: number, patch: Partial<PathRegexpRule>) =>
		onChange(rules.map((r, i) => (i === index ? { ...r, ...patch } : r)));

	return (
		<div className="rewrite-rows">
			{rules.map((rule, i) => (
				<div key={rows.keys[i]} className="header-row rewrite-row">
					<div className="header-row-main">
						<input
							type="text"
							className="header-row-value-input"
							placeholder="^/old/(.*)"
							aria-label={`Pattern ${i + 1}`}
							value={rule.find}
							onChange={(e) => update(i, { find: e.target.value })}
							maxLength={1024}
							disabled={disabled}
						/>
						<span className="rewrite-arrow" aria-hidden="true">
							&rarr;
						</span>
						<input
							type="text"
							className="header-row-value-input rewrite-wrap-input"
							placeholder="/new/$1"
							aria-label={`Replacement ${i + 1}`}
							value={rule.replace}
							onChange={(e) => update(i, { replace: e.target.value })}
							maxLength={1024}
							disabled={disabled}
						/>
						<button
							type="button"
							className="btn btn-ghost header-row-delete"
							onClick={() => {
								rows.remove(i);
								onChange(rules.filter((_, idx) => idx !== i));
							}}
							disabled={disabled}
							aria-label={`Remove pattern ${i + 1}`}
						>
							&#x2715;
						</button>
					</div>
				</div>
			))}
			<button
				type="button"
				className="btn btn-ghost rewrite-add"
				onClick={() => {
					rows.add();
					onChange([...rules, { find: "", replace: "" }]);
				}}
				disabled={disabled}
			>
				+ Add Pattern
			</button>
			<span className="rewrite-hint">Matches against the path. Use $1, $2 for capture groups.</span>
		</div>
	);
}

function QueryOperations({
	ops,
	onChange,
	disabled,
}: {
	ops: QueryOperation[];
	onChange: (ops: QueryOperation[]) => void;
	disabled?: boolean;
}) {
	const rows = useRowKeys(ops.length);

	const update = (index: number, patch: Partial<QueryOperation>) =>
		onChange(ops.map((o, i) => (i === index ? { ...o, ...patch } : o)));

	return (
		<div className="rewrite-rows">
			{ops.map((op, i) => (
				<div key={rows.keys[i]} className="header-row rewrite-row">
					<div className="header-row-main">
						<div className="header-row-op">
							<select
								className="header-row-op-select"
								aria-label={`Operation ${i + 1}`}
								value={op.op}
								onChange={(e) => {
									const next = e.target.value as QueryOp;
									update(i, next === "delete" ? { op: next, value: "" } : { op: next });
								}}
								disabled={disabled}
							>
								{queryOps.map((o) => (
									<option key={o} value={o}>
										{o}
									</option>
								))}
							</select>
						</div>
						<input
							type="text"
							className="header-row-key-input"
							placeholder="param"
							aria-label={`Parameter ${i + 1}`}
							value={op.key}
							onChange={(e) => update(i, { key: e.target.value })}
							maxLength={255}
							disabled={disabled}
						/>
						{op.op !== "delete" && (
							<input
								type="text"
								className="header-row-value-input rewrite-wrap-input"
								placeholder={valuePlaceholder[op.op]}
								aria-label={`${op.op === "rename" ? "New name" : "Value"} ${i + 1}`}
								value={op.value}
								onChange={(e) => update(i, { value: e.target.value })}
								maxLength={1024}
								disabled={disabled}
							/>
						)}
						<button
							type="button"
							className="btn btn-ghost header-row-delete"
							onClick={() => {
								rows.remove(i);
								onChange(ops.filter((_, idx) => idx !== i));
							}}
							disabled={disabled}
							aria-label={`Remove query operation ${i + 1}`}
						>
							&#x2715;
						</button>
					</div>
				</div>
			))}
			<button
				type="button"
				className="btn btn-ghost rewrite-add"
				onClick={() => {
					rows.add();
					onChange([...ops, { op: "set", key: "", value: "" }]);
				}}
				disabled={disabled}
			>
				+ Add Query Operation
			</button>
			{ops.length > 1 && <span className="rewrite-hint">Applied from top to bottom.</span>}
		</div>
	);
}
