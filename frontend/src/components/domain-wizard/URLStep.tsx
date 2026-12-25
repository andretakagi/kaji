import { parseUrl } from "./parseUrl";

import type { WizardDraft } from "./useWizardDraft";

export function URLStep({
	model,
}: {
	model: Pick<WizardDraft, "urlInput" | "setUrlInput" | "existingDomains">;
}) {
	const { urlInput, setUrlInput, existingDomains } = model;
	return (
		<div className="wizard-section">
			<div className="form-row">
				<div className="form-field">
					<label htmlFor="wizard-url-input">URL</label>
					<input
						id="wizard-url-input"
						type="text"
						placeholder="example.com, api.example.com, example.com/api"
						value={urlInput}
						onChange={(e) => setUrlInput(e.target.value)}
						maxLength={500}
						required
					/>
				</div>
			</div>
			{(() => {
				const parsed = parseUrl(urlInput);
				if (!parsed.subPrefix && !parsed.path) return null;
				const parts: string[] = [];
				if (parsed.subPrefix) {
					parts.push(`subdomain "${parsed.subPrefix}" under ${parsed.domain}`);
				}
				if (parsed.path) {
					const pathTargetLabel = parsed.subPrefix
						? `${parsed.subPrefix}.${parsed.domain}`
						: parsed.domain;
					parts.push(`path rule "${parsed.path}" on ${pathTargetLabel}`);
				}
				const parentExists = existingDomains.some(
					(d) => d.name.toLowerCase() === parsed.domain.toLowerCase(),
				);
				return (
					<div className="wizard-subdomain-hint">
						This will create {parts.join(" and ")}
						{!parentExists && parsed.subPrefix && ` (${parsed.domain} will be auto-created)`}
					</div>
				);
			})()}
		</div>
	);
}
