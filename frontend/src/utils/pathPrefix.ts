import type { RewriteConfig } from "../types/domain";
import { defaultRewriteConfig } from "../types/domain";

export function pathPrefix(match: string, value: string): string {
	if (match !== "prefix") return "";
	const path = value.trim();
	const prefix = path.endsWith("/*") ? path.slice(0, -2) : path.replace(/\/$/, "");
	return prefix.startsWith("/") && prefix !== "/" && !/[\s*?#{}]/.test(prefix) ? prefix : "";
}

export function setStripPrefix(
	value: RewriteConfig | null | undefined,
	prefix: string,
): RewriteConfig | null {
	if (!prefix && value?.path_mode !== "prefix") {
		return value?.path_mode === "" && !value.query.length ? null : (value ?? null);
	}
	const next = {
		...defaultRewriteConfig,
		...value,
		path_mode: "prefix" as const,
		strip_path_prefix: prefix,
		prepend_path_prefix: value?.path_mode === "prefix" ? value.prepend_path_prefix : "",
	};
	if (!prefix && !next.prepend_path_prefix) {
		if (!next.query.length) return null;
		return { ...next, path_mode: "" };
	}
	return next;
}

export function moveStripPrefix(
	value: RewriteConfig | null | undefined,
	previous: string,
	next: string,
): RewriteConfig | null | undefined {
	return previous && value?.path_mode === "prefix" && value.strip_path_prefix === previous
		? setStripPrefix(value, next)
		: value;
}
