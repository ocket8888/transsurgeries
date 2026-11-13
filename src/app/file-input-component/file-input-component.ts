/**
 * Copyright (C) 2026 ocket8888
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */
import { booleanAttribute, Component, ElementRef, inject, input, model, signal, viewChild } from "@angular/core";
import { ControlValueAccessor, FormsModule, NgControl } from "@angular/forms";
import { FORM_FIELD, FormField, type Field, type FormValueControl } from "@angular/forms/signals";
import { MAT_FORM_FIELD, MatFormFieldControl } from "@angular/material/form-field";

/**
 * A component that allows tracking a file input through ngModel and reactive
 * forms - also compatible with the matInput directive.
 */
@Component({
	host: {
		// the names of these events are not up to me
		// eslint-disable-next-line @typescript-eslint/naming-convention
		"(focusin)": "focusIn()",
		// eslint-disable-next-line @typescript-eslint/naming-convention
		"(focusout)": "focusOut($event)",
	},
	imports: [FormsModule],
	providers: [{ provide: MatFormFieldControl, useExisting: FileInputComponent }],
	selector: "transsurgeries-file-input",
	styleUrl: "./file-input-component.scss",
	templateUrl: "./file-input-component.html",
})
export class FileInputComponent implements FormValueControl<File | null>, ControlValueAccessor {
	/** Counter for giving controls unique IDs. */
	public static nextID = 0;

	/**
	 * The ID of the file input component - used for linking accessibility
	 * elements.
	 */
	public readonly id = `transsurgeries-file-input-${++FileInputComponent.nextID}`;

	/**
	 * The tracked file value. `null` indicates that no file has yet been
	 * selected.
	 */
	public readonly value = model<File | null>(null);

	/** Tracks whether the control is focused. */
	public focused = signal(false);

	/** Tracks whether the control is empty. */
	public get empty(): boolean {
		return this.value() === null;
	}

	/** Tracks if the component should be in an error state when empty. */
	public readonly required = input<boolean, unknown>(false, {
		transform: booleanAttribute,
	});

	/** Tracks whether the control is disabled. */
	public readonly disabled = model<boolean>(false);

	/** Tracks whether a mat-label may occupy the control space. */
	public get shouldLabelFloat(): boolean {
		return true;
		// this would be more accurate but the UI for an empty file input still
		// takes up space. So maybe uncomment this if you ever change that
		// styling
		// return !this.empty || this.focused();
	}

	// file inputs are never autofilled for security reasons
	public readonly autofilled = false;

	/** A list of supported file types, either as extensions or MIME types. */
	public readonly allowedFileTypes = input<string | Array<string>>("*");

	/** The raw acceptable file string as passed to underlying the file input. */
	public get accept(): string {
		const allowed = this.allowedFileTypes();
		return typeof allowed === "string" ? allowed : allowed.join(",");
	}

	private onChange: null | ((f: File | null) => void) = null;
	private onTouched: null | (() => void) = null;

	/** A reference to the control bound to this - if any. */
	public readonly ngControl = inject(NgControl, { optional: true, self: true });
	/** A reference to the form field provider. */
	protected readonly formField = inject(MAT_FORM_FIELD, { optional: true });
	/** A reference to the form field control provider. */
	protected readonly formFieldControl = inject<FormField<File> | null>(FORM_FIELD, { optional: true, self: true });

	public get ngField(): Field<File> | null {
		return this.formFieldControl?.field() ?? null;
	}

	/** A reference to the raw HTML input element. */
	protected readonly input = viewChild.required<ElementRef<HTMLInputElement>>("input");

	private readonly elementRef = inject(ElementRef);

	constructor() {
		if (this.ngControl !== null) {
			this.ngControl.valueAccessor = this;
		}
	}

	public updateValue(): void {
		const files = this.input().nativeElement.files;
		this.writeValue(files ? files[0] : null);
		this.onChange?.(this.value());
	}

	/** Handles the control being focused. */
	public focusIn(): void {
		this.focused.set(true);
	}

	/** Handles the control losing user focus. */
	public focusOut(event: FocusEvent): void {
		if (!this.elementRef.nativeElement.contains(event.relatedTarget)) {
			this.focused.set(false);
			this.onTouched?.();
		}
	}

	/**
	 * Handles the container for this input being clicked - happens in the
	 * context of a MatFormField.
	 */
	public onContainerClick(): void {
		this.input().nativeElement.focus();
	}

	/**
	 * Sets the elements that describe the control as the file input's
	 * `aria-describedby` attribute.
	 */
	public setDescribedByIds(ids: Array<string>): void {
		this.input().nativeElement.setAttribute("ariaDescribedBy", ids.join(" "));
	}

	/** @inheritdoc */
	public writeValue(value: File | null): void {
		this.value.set(value);
		this.onTouched?.();
	}

	/** @inheritdoc */
	public registerOnChange(fn: () => void): void {
		this.onChange = fn;
	}

	/** @inheritdoc */
	public registerOnTouched(fn: () => void): void {
		this.onTouched = fn;
	}

	/** @inheritdoc */
	public setDisabledState(isDisabled: boolean): void {
		this.disabled.set(isDisabled);
	}
}
