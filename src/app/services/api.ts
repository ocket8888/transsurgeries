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
import { HttpClient } from "@angular/common/http";
import { inject, Service } from "@angular/core";

import { environment } from "@environment";
import type { Surgeon } from "@model";
import { firstValueFrom } from "rxjs";

@Service()
export class APIService {
	private readonly http = inject(HttpClient);
	private readonly apiBase = environment.apiURL.replace(/\/+$/, "");

	public async get<T>(url: string): Promise<T> {
		return firstValueFrom(this.http.get<T>(`${this.apiBase}/${url.replace(/^\/+/, "")}`));
	}

	public async getSurgeons(): Promise<Array<Surgeon>> {
		return this.get("surgeons");
	}
}
