import type { CreateDomainFullRequest, Domain } from "../types/domain";
import { PathsStep } from "./domain-wizard/PathsStep";
import { RootRuleStep } from "./domain-wizard/RootRuleStep";
import { SubdomainsStep } from "./domain-wizard/SubdomainsStep";
import { URLStep } from "./domain-wizard/URLStep";
import { useWizardDraft } from "./domain-wizard/useWizardDraft";
import WizardReview from "./WizardReview";

interface Props {
	onCreate: (req: CreateDomainFullRequest) => Promise<void>;
	onCancel: () => void;
	existingDomains: Domain[];
}

const STEP_LABELS = ["URL", "Root Domain Rule", "Subdomain Rules", "Paths", "Review"];

export default function DomainWizard({ onCreate, onCancel, existingDomains }: Props) {
	const model = useWizardDraft(onCreate, existingDomains);
	const {
		step,
		setStep,
		highestStep,
		submitting,
		error,
		urlInput,
		data,
		pathFormActive,
		setPathFormActive,
		subFormActive,
		resetPathForm,
		goToStep,
		handleNext,
		handleBack,
		handleStepClick,
		handleSubmit,
		allPaths,
		rootRuleSupported,
	} = model;
	return (
		<div className="domain-wizard">
			<div className="wizard-steps">
				{STEP_LABELS.map((label, i) => (
					<button
						type="button"
						key={label}
						className={`wizard-step${i === step ? " active" : ""}${i < step ? " completed" : ""}`}
						onClick={() => handleStepClick(i)}
						tabIndex={i < step || i <= highestStep ? 0 : -1}
						disabled={submitting || (i > step && i > highestStep)}
					>
						{i > 0 && <div className="wizard-step-connector" />}
						<div className="wizard-step-number">{i + 1}</div>
						<div className="wizard-step-label">{label}</div>
					</button>
				))}
			</div>

			{error && (
				<div className="inline-error" role="alert">
					{error}
				</div>
			)}

			<div className="wizard-step-content">
				{step === 0 && <URLStep model={model} />}

				{step === 1 && <RootRuleStep model={model} />}

				{step === 2 && <SubdomainsStep model={model} />}

				{step === 3 && <PathsStep model={model} />}

				{step === 4 && <WizardReview data={data} onEditStep={setStep} disabled={submitting} />}
			</div>

			<div className="wizard-nav">
				{step === 0 ? (
					<button type="button" className="btn btn-ghost" onClick={onCancel} disabled={submitting}>
						Cancel
					</button>
				) : (
					<button
						type="button"
						className="btn btn-ghost"
						onClick={handleBack}
						disabled={submitting}
					>
						Back
					</button>
				)}

				<div className="wizard-nav-right">
					{step === 0 && (
						<button
							type="button"
							className="btn btn-primary"
							onClick={handleNext}
							disabled={submitting || !urlInput.trim()}
						>
							Next
						</button>
					)}
					{step === 1 && (
						<button
							type="button"
							className="btn btn-primary"
							onClick={handleNext}
							disabled={submitting || !rootRuleSupported}
						>
							Next
						</button>
					)}
					{step === 2 && !subFormActive && (
						<button
							type="button"
							className={data.subdomains.length > 0 ? "btn btn-primary" : "btn btn-ghost"}
							onClick={() => {
								resetPathForm();
								setPathFormActive(false);
								goToStep(3);
							}}
						>
							{data.subdomains.length > 0 ? "Continue to Paths" : "Skip to Paths"}
						</button>
					)}
					{step === 3 && !pathFormActive && allPaths.length === 0 && (
						<button type="button" className="btn btn-ghost" onClick={() => goToStep(4)}>
							Skip to Review
						</button>
					)}
					{step === 3 && !pathFormActive && allPaths.length > 0 && (
						<button type="button" className="btn btn-primary" onClick={() => goToStep(4)}>
							Continue to Review
						</button>
					)}
					{step === 4 && (
						<button
							type="button"
							className="btn btn-primary submit-btn"
							onClick={handleSubmit}
							disabled={submitting}
						>
							{submitting ? "Creating..." : "Create Domain"}
						</button>
					)}
				</div>
			</div>
		</div>
	);
}
