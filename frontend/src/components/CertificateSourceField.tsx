import { useId } from "react";
import type { CertificateSource } from "../types/domain";

export default function CertificateSourceField({
	value,
	onChange,
	disabled = false,
}: {
	value: CertificateSource;
	onChange: (value: CertificateSource) => void;
	disabled?: boolean;
}) {
	const id = useId();
	return (
		<div className="form-row">
			<div className="form-field">
				<label htmlFor={id}>Certificate source</label>
				<select
					id={id}
					value={value}
					disabled={disabled}
					onChange={(e) => onChange(e.target.value === "internal" ? "internal" : "automatic")}
					aria-describedby={`${id}-hint`}
				>
					<option value="automatic">Automatic</option>
					<option value="internal">Internal CA</option>
				</select>
				<span id={`${id}-hint`} className="field-hint">
					{value === "internal"
						? "Devices must trust this Caddy server's root certificate. Download it in Settings > HTTPS."
						: "Uses Caddy's existing certificate settings for this hostname."}
				</span>
			</div>
		</div>
	);
}
