import type { RewriteConfig } from "../types/domain";

export function rewriteSummary(rw: RewriteConfig): { label: string; value: string }[] {
	const rows: { label: string; value: string }[] = [];
	if (rw.path_mode === "prefix") {
		if (rw.strip_path_prefix) rows.push({ label: "Strip prefix", value: rw.strip_path_prefix });
		if (rw.prepend_path_prefix) {
			rows.push({ label: "Prepend prefix", value: rw.prepend_path_prefix });
		}
	}
	if (rw.path_mode === "regex" && rw.path_regexp.length > 0) {
		rows.push({
			label: "Rewrite path",
			value: rw.path_regexp.map((r) => `${r.find} \u2192 ${r.replace}`).join("; "),
		});
	}
	if (rw.path_mode === "set" && rw.set_path) {
		rows.push({ label: "Rewrite path", value: rw.set_path });
	}
	if (rw.query.length > 0) {
		rows.push({
			label: "Rewrite query",
			value: rw.query
				.map((q) => {
					if (q.op === "delete") return `delete ${q.key}`;
					if (q.op === "rename") return `rename ${q.key} \u2192 ${q.value}`;
					return `${q.op} ${q.key}=${q.value}`;
				})
				.join("; "),
		});
	}
	return rows;
}
