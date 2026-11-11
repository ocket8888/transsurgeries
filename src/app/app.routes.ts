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
import { Routes } from "@angular/router";
import { AddSurgeonComponent } from "./add-surgeon-component/add-surgeon-component";
import { SugreonListComponent } from "./sugreon-list-component/sugreon-list-component";

export const routes: Routes = [
	{
		component: AddSurgeonComponent,
		path: "new-surgeon",
	},
	{
		component: SugreonListComponent,
		path: "",
	},
];
