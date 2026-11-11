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
import { Component, Input } from "@angular/core";
import { MatButtonModule } from "@angular/material/button";
import { MatCardModule } from "@angular/material/card";

import type { Surgeon } from "../model";

@Component({
	imports: [MatCardModule, MatButtonModule],
	selector: "transsurgeries-surgeon-card",
	styleUrl: "./surgeon-card.scss",
	templateUrl: "./surgeon-card.html",
})
export class SurgeonCardComponent {
	@Input({ required: true })
	public surgeon!: Surgeon;

	public get email(): string {
		return `mailto:${this.surgeon.email}`;
	}

	public get phone(): string {
		return `tel:${this.surgeon.phone}`;
	}
}
