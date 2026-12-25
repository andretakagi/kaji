export function parseUrl(input: string): {
	domain: string;
	subPrefix: string | null;
	path: string | null;
} {
	const trimmed = input.trim().replace(/^https?:\/\//, "");
	const slashIdx = trimmed.indexOf("/");
	const host = slashIdx >= 0 ? trimmed.slice(0, slashIdx) : trimmed;
	const path = slashIdx >= 0 ? trimmed.slice(slashIdx) : null;
	const parts = host.split(".");
	if (parts.length >= 3) {
		return {
			domain: parts.slice(1).join("."),
			subPrefix: parts[0],
			path,
		};
	}
	return { domain: host, subPrefix: null, path };
}
