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
import { Component, inject, signal, type OnInit } from "@angular/core";
import { RouterModule } from "@angular/router";

import type { Surgeon } from "@model";
import { APIService } from "@services";
import { SurgeonCardComponent } from "../surgeon-card/surgeon-card";

@Component({
	imports: [SurgeonCardComponent, RouterModule],
	selector: "transsurgeries-sugreon-list-component",
	styleUrl: "./sugreon-list-component.scss",
	templateUrl: "./sugreon-list-component.html",
})
export class SugreonListComponent implements OnInit {
	public surgeons = signal(new Array<Surgeon>());

	private readonly api = inject(APIService);

	public ngOnInit(): void {
		this.api
			.getSurgeons()
			.then(ss => {
				this.surgeons.set(ss);
			})
			.catch(e => {
				console.error("failed fetching surgeons:", e);
			});
	}
}
