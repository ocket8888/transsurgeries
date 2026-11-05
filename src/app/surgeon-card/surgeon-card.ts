import { Component, Input } from "@angular/core";

import type { Surgeon } from "../model";

@Component({
	imports: [],
	selector: "transsurgeries-surgeon-card",
	styleUrl: "./surgeon-card.scss",
	templateUrl: "./surgeon-card.html",
})
export class SurgeonCardComponent {
	@Input({ required: true })
	public surgeon!: Surgeon;
}
