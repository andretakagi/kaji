import type { RewriteConfig } from "../types/domain";
import { setStripPrefix } from "../utils/pathPrefix";
import { Toggle } from "./Toggle";

const options = [
	{ value: "keep", label: "Keep prefix" },
	{ value: "strip", label: "Strip prefix" },
] as const;

export function PathPrefixControl({
	prefix,
	value,
	onChange,
	rewriteId,
	disabled,
}: {
	prefix: string;
	value: RewriteConfig | null | undefined;
	onChange: (value: RewriteConfig | null) => void;
	rewriteId: string;
	disabled?: boolean;
}) {
	if (!prefix) return null;
	const custom =
		!!value &&
		(value.path_mode === "regex" ||
			value.path_mode === "set" ||
			(value.path_mode === "prefix" &&
				!!value.strip_path_prefix &&
				value.strip_path_prefix !== prefix));
	const strip = value?.path_mode === "prefix" && value.strip_path_prefix === prefix;
	const prepend = value?.path_mode === "prefix" ? value.prepend_path_prefix : "";
	return (
		<div className="form-field path-prefix-control">
			<span className="form-label">Path prefix</span>
			<Toggle<"keep" | "strip" | "">
				options={options}
				value={custom ? "" : strip ? "strip" : "keep"}
				onChange={(mode: "keep" | "strip" | "") =>
					onChange(setStripPrefix(value, mode === "strip" ? prefix : ""))
				}
				disabled={disabled || custom}
				aria-label="Path prefix"
			/>
			{custom ? (
				<span className="field-hint">
					Custom path rewrite configured. <a href={`#${rewriteId}`}>Edit URI Rewrite</a>
				</span>
			) : (
				<span className="field-hint">
					{prefix}/settings &rarr; {prepend}
					{strip ? "" : prefix}/settings
				</span>
			)}
		</div>
	);
}
