import type { ErrorConfig, HandlerType } from "../../types/domain";
import {
	defaultErrorConfig,
	defaultFileServerConfig,
	defaultRedirectConfig,
	defaultReverseProxyConfig,
	defaultStaticResponseConfig,
	handlerOptionsWithNone,
	rewriteSupported,
} from "../../types/domain";
import CertificateSourceField from "../CertificateSourceField";
import { DomainToggleGrid } from "../DomainToggleGrid";
import HandlerConfig from "../HandlerConfig";
import { RewriteSection } from "../handler-config/RewriteSection";
import { Toggle } from "../Toggle";
import type { HandlerSelection } from "./types";
import type { WizardDraft } from "./useWizardDraft";
import { isSupportedHandler } from "./validation";

export function SubdomainEditor({
	model,
	editing,
}: {
	model: Pick<
		WizardDraft,
		| "data"
		| "subCertificateSource"
		| "setSubCertificateSource"
		| "subPrefix"
		| "setSubPrefix"
		| "subHandlerType"
		| "setSubHandlerType"
		| "subHandlerConfig"
		| "setSubHandlerConfig"
		| "subRewrite"
		| "setSubRewrite"
		| "subTogglesOpen"
		| "setSubTogglesOpen"
		| "subToggles"
		| "setSubToggles"
	>;
	editing: boolean;
}) {
	const {
		data,
		subCertificateSource,
		setSubCertificateSource,
		subPrefix,
		setSubPrefix,
		subHandlerType,
		setSubHandlerType,
		subHandlerConfig,
		setSubHandlerConfig,
		subRewrite,
		setSubRewrite,
		subTogglesOpen,
		setSubTogglesOpen,
		subToggles,
		setSubToggles,
	} = model;
	return (
		<>
			<CertificateSourceField value={subCertificateSource} onChange={setSubCertificateSource} />
			<div className="form-row">
				<div className="form-field">
					<label htmlFor="wizard-sub-prefix">Subdomain</label>
					<div className="wizard-sub-input-row">
						<input
							id="wizard-sub-prefix"
							type="text"
							placeholder="api"
							value={subPrefix}
							onChange={(e) => setSubPrefix(e.target.value)}
							maxLength={63}
							required
						/>
						<span className="wizard-sub-suffix">.{data.name}</span>
					</div>
				</div>
			</div>

			<div className="form-row">
				<div className="form-field">
					<span className="form-label">Handler</span>
					<Toggle
						options={handlerOptionsWithNone}
						value={subHandlerType}
						onChange={(next: HandlerSelection) => {
							setSubHandlerType(next);
							if (next === "reverse_proxy") {
								setSubHandlerConfig({
									...defaultReverseProxyConfig,
								});
							} else if (next === "static_response") {
								setSubHandlerConfig({
									...defaultStaticResponseConfig,
								});
							} else if (next === "redirect") {
								setSubHandlerConfig({
									...defaultRedirectConfig,
								});
							} else if (next === "file_server") {
								setSubHandlerConfig({
									...defaultFileServerConfig,
								});
							} else if (next === "error") {
								setSubHandlerConfig({
									...defaultErrorConfig,
								});
							} else {
								setSubHandlerConfig({});
							}
						}}
					/>
				</div>
			</div>

			{subHandlerType !== "none" && isSupportedHandler(subHandlerType) && (
				<HandlerConfig
					type={subHandlerType as HandlerType}
					config={subHandlerConfig}
					onChange={setSubHandlerConfig}
					disabled={false}
					domain={`${subPrefix || "sub"}.${data.name}`}
				/>
			)}

			{rewriteSupported(subHandlerType) && (
				<RewriteSection value={subRewrite} onChange={setSubRewrite} />
			)}

			<div className="rule-form-overrides">
				<button
					type="button"
					className="btn btn-ghost rule-form-overrides-toggle"
					onClick={() => setSubTogglesOpen(!subTogglesOpen)}
				>
					<span className={subTogglesOpen ? "chevron open" : "chevron"} />
					Toggles
				</button>
				{subTogglesOpen && (
					<div className="rule-form-overrides-body">
						<DomainToggleGrid
							toggles={subToggles}
							onUpdate={(key, value) =>
								setSubToggles((prev) => ({
									...prev,
									[key]: value,
								}))
							}
							idPrefix="wizard-sub-toggle"
							domain={`${subPrefix || "sub"}.${data.name}`}
							hideHeaders={subHandlerType === "static_response"}
							errorMessage={
								subHandlerType === "error" ? (subHandlerConfig as ErrorConfig).message : undefined
							}
							isCreate
							isPath={!editing}
						/>
					</div>
				)}
			</div>
		</>
	);
}
