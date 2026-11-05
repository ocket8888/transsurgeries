/*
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
import { Component, signal } from "@angular/core";
import { RouterOutlet } from "@angular/router";
import { SurgeonCardComponent } from "./surgeon-card/surgeon-card";
import type { Surgeon } from "./model";

@Component({
	imports: [RouterOutlet, SurgeonCardComponent],
	selector: "transsurgeries-root",
	styleUrl: "./app.scss",
	templateUrl: "./app.html",
})
export class RootAppComponent {
	protected readonly title = signal("transsurgeries");
	public readonly surgeons: Array<Surgeon> = [
		{
			email: null,
			location: null,
			name: "Dr. Test Questington",
			phone: null,
			photo: null,
		},
		{
			email: null,
			location: null,
			name: "Dr. Foo Barman",
			phone: null,
			photo: null,
		},
	];
}
