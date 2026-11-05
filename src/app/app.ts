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
