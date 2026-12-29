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

export function RootRuleStep({ model }: { model: Pick<WizardDraft, "data" | "setData"> }) {
	const { data, setData } = model;
	return (
		<div className="wizard-section">
			<CertificateSourceField
				value={data.certificateSource}
				onChange={(certificateSource) => setData((prev) => ({ ...prev, certificateSource }))}
			/>
			<div className="form-row">
				<div className="form-field">
					<span className="form-label">Handler</span>
					<Toggle
						options={handlerOptionsWithNone}
						value={data.rootRule.handlerType}
						onChange={(next: HandlerSelection) => {
							setData((prev) => ({
								...prev,
								rootRule: {
									...prev.rootRule,
									handlerType: next,
									handlerConfig:
										next === "reverse_proxy"
											? { ...defaultReverseProxyConfig }
											: next === "static_response"
												? { ...defaultStaticResponseConfig }
												: next === "redirect"
													? { ...defaultRedirectConfig }
													: next === "file_server"
														? { ...defaultFileServerConfig }
														: next === "error"
															? { ...defaultErrorConfig }
															: {},
								},
							}));
						}}
					/>
				</div>
			</div>

			{!isSupportedHandler(data.rootRule.handlerType) && (
				<div className="alert-warning" role="status">
					This handler type is not yet supported.
				</div>
			)}

			{data.rootRule.handlerType !== "none" && isSupportedHandler(data.rootRule.handlerType) && (
				<HandlerConfig
					type={data.rootRule.handlerType as HandlerType}
					config={data.rootRule.handlerConfig}
					onChange={(config) =>
						setData((prev) => ({
							...prev,
							rootRule: { ...prev.rootRule, handlerConfig: config },
						}))
					}
					disabled={false}
					domain={data.name}
				/>
			)}

			{rewriteSupported(data.rootRule.handlerType) && (
				<RewriteSection
					value={data.rootRule.rewrite}
					onChange={(rewrite) =>
						setData((prev) => ({ ...prev, rootRule: { ...prev.rootRule, rewrite } }))
					}
				/>
			)}

			<div className="wizard-step-divider" />
			<span className="form-label">Toggles</span>
			<DomainToggleGrid
				toggles={data.toggles}
				onUpdate={(key, value) =>
					setData((prev) => ({
						...prev,
						toggles: { ...prev.toggles, [key]: value },
					}))
				}
				idPrefix="wizard-domain"
				domain={data.name}
				hideHeaders={data.rootRule.handlerType === "static_response"}
				errorMessage={
					data.rootRule.handlerType === "error"
						? (data.rootRule.handlerConfig as ErrorConfig).message
						: undefined
				}
				isCreate
			/>
		</div>
	);
}
