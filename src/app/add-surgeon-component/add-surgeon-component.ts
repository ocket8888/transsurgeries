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
import { Component, inject, type Signal, signal } from "@angular/core";
import { FormsModule } from "@angular/forms";
import { MatCardModule } from "@angular/material/card";
import { MatButtonModule } from "@angular/material/button";
import { MatFormFieldModule } from "@angular/material/form-field";
import { MatInputModule } from "@angular/material/input";

import { APIService } from "@services";
import { FileInputComponent } from "../file-input-component/file-input-component";

@Component({
	imports: [MatCardModule, MatButtonModule, MatFormFieldModule, FormsModule, MatInputModule, FileInputComponent],
	selector: "transsurgeries-add-surgeon",
	styleUrl: "./add-surgeon-component.scss",
	templateUrl: "./add-surgeon-component.html",
})
export class AddSurgeonComponent {
	private readonly api = inject(APIService);

	public name = signal("");
	public location = signal("");
	public phone = signal("");
	public email = signal("");
	public photo: Signal<File | null> = signal(null);

	public async submit(): Promise<void> {
		const s = {
			email: this.email().trim() ? this.email().trim() : null,
			location: this.location().trim() ? this.location().trim() : null,
			name: this.name().trim(),
			phone: this.phone().trim() ? this.phone().trim() : null,
			photo: null,
		};
		console.log(this);
		try {
			const created = await this.api.createSurgeon(s);
			console.log("created new surgeon:", created);
			const photo = this.photo();
			if (photo !== null) {
				await this.api.updateSurgeonPhoto(created, photo);
			}
			console.log("updated surgeon photo");
		} catch (e) {
			console.error("failed to create surgeon:", e);
		}
	}
}
