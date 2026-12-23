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
import { HttpClient } from "@angular/common/http";
import { inject, Service } from "@angular/core";

import { environment } from "@environment";
import type { Surgeon } from "@model";
import { firstValueFrom } from "rxjs";

/**
 * Controls access to the transsurgeries server.
 */
@Service()
export class APIService {
	private readonly http = inject(HttpClient);
	private readonly apiBase = environment.apiURL.replace(/\/+$/, "");

	/**
	 * Sends a `GET` request to the server.
	 *
	 * @param url The URL (relative to the environment-configured API URL) to be
	 * requested.
	 * @returns The server's response.
	 */
	public async get<T>(url: string): Promise<T> {
		return firstValueFrom(this.http.get<T>(`${this.apiBase}/${url.replace(/^\/+/, "")}`));
	}

	/**
	 * Sends a `POST` request to the server.
	 *
	 * @param url The URL (relative to the environment-configured API URL) to be requested.
	 * @param body The request body to send.
	 * @param headers Any and all headers to send with the HTTP request.
	 * @returns The server's response.
	 */
	public async post<T>(url: string, body: unknown, headers: Record<string, string> | undefined = undefined): Promise<T> {
		return firstValueFrom(this.http.post<T>(`${this.apiBase}/${url.replace(/^\/+/, "")}`, body, { headers }));
	}

	/**
	 * Gets surgeons from the server.
	 *
	 * @returns All surgeons stored in the server.
	 */
	public async getSurgeons(): Promise<Array<Surgeon>> {
		return this.get("surgeons");
	}

	/**
	 * Creates a new surgeon.
	 *
	 * @param s The server to be created.
	 * @returns The created surgeon - including the server-generated ID.
	 */
	public async createSurgeon(s: Omit<Surgeon, "id">): Promise<Surgeon> {
		return this.post("surgeons", s);
	}

	/**
	 * Updates a surgeon's photo.
	 *
	 * @param s The surgeon to be updated, or simply its ID.
	 * @param f The file to be used as the surgeon's new photo.
	 */
	public async updateSurgeonPhoto(s: Surgeon | number, f: File): Promise<void> {
		const id = typeof s === "number" ? s : s.id;
		// This is set by some RFC that im not going to bother looking up so
		// that i can give it by number to some goddamn robot.
		// eslint-disable-next-line @typescript-eslint/naming-convention
		return this.post(`surgeons/${id}/photo`, await f.arrayBuffer(), { "Content-Type": f.type });
	}
}
