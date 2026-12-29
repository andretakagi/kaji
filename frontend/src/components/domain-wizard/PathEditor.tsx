import type { ErrorConfig, HandlerType, PathMatch } from "../../types/domain";
import {
	defaultErrorConfig,
	defaultFileServerConfig,
	defaultRedirectConfig,
	defaultReverseProxyConfig,
	defaultStaticResponseConfig,
	handlerOptions,
	httpMethodOptions,
	pathMatchOptions,
	rewriteSupported,
} from "../../types/domain";
import { moveStripPrefix, pathPrefix } from "../../utils/pathPrefix";
import { pathMatchWarning } from "../../utils/validate";
import { DomainToggleGrid } from "../DomainToggleGrid";
import HandlerConfig from "../HandlerConfig";
import { RewriteSection } from "../handler-config/RewriteSection";
import { Toggle } from "../Toggle";
import type { WizardDraft } from "./useWizardDraft";
import { isSupportedHandler } from "./validation";

export function PathEditor({
	model,
	editing,
}: {
	model: Pick<
		WizardDraft,
		| "data"
		| "pathTarget"
		| "setPathTarget"
		| "pathMatch"
		| "setPathMatch"
		| "pathMatchValue"
		| "setPathMatchValue"
		| "methodMatch"
		| "setMethodMatch"
		| "pathHandlerType"
		| "setPathHandlerType"
		| "pathHandlerConfig"
		| "setPathHandlerConfig"
		| "pathRewrite"
		| "setPathRewrite"
		| "pathOverridesOpen"
		| "setPathOverridesOpen"
		| "pathToggleOverrides"
		| "setPathToggleOverrides"
		| "pathTargetOptions"
	>;
	editing: boolean;
}) {
	const {
		data,
		pathTarget,
		setPathTarget,
		pathMatch,
		setPathMatch,
		pathMatchValue,
		setPathMatchValue,
		methodMatch,
		setMethodMatch,
		pathHandlerType,
		setPathHandlerType,
		pathHandlerConfig,
		setPathHandlerConfig,
		pathRewrite,
		setPathRewrite,
		pathOverridesOpen,
		setPathOverridesOpen,
		pathToggleOverrides,
		setPathToggleOverrides,
		pathTargetOptions,
	} = model;
	return (
		<>
			{pathTargetOptions.length > 1 && (
				<div className="form-row">
					<div className="form-field">
						<label htmlFor="wizard-rule-target">{editing ? "Target Domain" : "Add path to"}</label>
						<select
							id="wizard-rule-target"
							value={pathTarget}
							onChange={(e) => setPathTarget(e.target.value)}
						>
							{pathTargetOptions.map((opt) => (
								<option key={opt.value} value={opt.value}>
									{opt.label}
								</option>
							))}
						</select>
					</div>
				</div>
			)}

			<div className="form-row">
				<div className="form-field">
					<label htmlFor="wizard-rule-path-match">Path Match</label>
					<Toggle<PathMatch>
						options={pathMatchOptions}
						value={pathMatch}
						onChange={(next) => {
							setPathRewrite(
								moveStripPrefix(
									pathRewrite,
									pathPrefix(pathMatch, pathMatchValue),
									pathPrefix(next, pathMatchValue),
								) ?? null,
							);
							setPathMatch(next);
						}}
					/>
				</div>
				<div className="form-field">
					<label htmlFor="wizard-rule-path-value">Path</label>
					<input
						id="wizard-rule-path-value"
						type="text"
						placeholder={
							pathMatch === "prefix"
								? "/api/"
								: pathMatch === "exact"
									? "/api/v1/health"
									: "^/api/.*"
						}
						value={pathMatchValue}
						onChange={(e) => {
							setPathRewrite(
								moveStripPrefix(
									pathRewrite,
									pathPrefix(pathMatch, pathMatchValue),
									pathPrefix(pathMatch, e.target.value),
								) ?? null,
							);
							setPathMatchValue(e.target.value);
						}}
						maxLength={253}
						required
					/>
					{pathMatchWarning(pathMatch, pathMatchValue) && (
						<span className="field-warning">{pathMatchWarning(pathMatch, pathMatchValue)}</span>
					)}
				</div>
			</div>

			<div className="form-row">
				<div className="form-field">
					<span className="form-label">Methods</span>
					<Toggle
						options={httpMethodOptions}
						value={methodMatch}
						onChange={setMethodMatch}
						aria-label="HTTP methods"
					/>
					{methodMatch.length === 0 && <span className="field-hint">All methods</span>}
				</div>
			</div>

			<div className="form-row">
				<div className="form-field">
					<span className="form-label">Handler Type</span>
					<Toggle
						options={handlerOptions}
						value={pathHandlerType}
						onChange={(next: HandlerType) => {
							setPathHandlerType(next);
							if (next === "reverse_proxy") {
								setPathHandlerConfig({
									...defaultReverseProxyConfig,
								});
							} else if (next === "static_response") {
								setPathHandlerConfig({
									...defaultStaticResponseConfig,
								});
							} else if (next === "redirect") {
								setPathHandlerConfig({
									...defaultRedirectConfig,
								});
							} else if (next === "file_server") {
								setPathHandlerConfig({
									...defaultFileServerConfig,
								});
							} else if (next === "error") {
								setPathHandlerConfig({
									...defaultErrorConfig,
								});
							} else {
								setPathHandlerConfig({});
							}
						}}
					/>
				</div>
			</div>

			{!isSupportedHandler(pathHandlerType) && (
				<div className="alert-warning" role="status">
					This handler type is not yet supported.
				</div>
			)}

			{isSupportedHandler(pathHandlerType) && (
				<HandlerConfig
					type={pathHandlerType}
					config={pathHandlerConfig}
					onChange={setPathHandlerConfig}
					disabled={false}
					domain={pathTarget ? `${pathTarget}.${data.name}` : data.name}
				/>
			)}

			{rewriteSupported(pathHandlerType) && (
				<RewriteSection
					prefix={pathPrefix(pathMatch, pathMatchValue)}
					value={pathRewrite}
					onChange={setPathRewrite}
				/>
			)}

			<div className="rule-form-overrides">
				<button
					type="button"
					className="btn btn-ghost rule-form-overrides-toggle"
					onClick={() => setPathOverridesOpen(!pathOverridesOpen)}
				>
					<span className={pathOverridesOpen ? "chevron open" : "chevron"} />
					Override domain toggles
				</button>
				{pathOverridesOpen && (
					<div className="rule-form-overrides-body">
						<DomainToggleGrid
							toggles={pathToggleOverrides}
							onUpdate={(key, value) =>
								setPathToggleOverrides((prev) => ({
									...prev,
									[key]: value,
								}))
							}
							idPrefix="wizard-rule-override"
							domain={pathTarget ? `${pathTarget}.${data.name}` : data.name}
							hideHeaders={pathHandlerType === "static_response"}
							errorMessage={
								pathHandlerType === "error" ? (pathHandlerConfig as ErrorConfig).message : undefined
							}
							isCreate
							isPath
						/>
					</div>
				)}
			</div>
		</>
	);
}
