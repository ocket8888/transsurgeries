import { Component, signal } from "@angular/core";
import { RouterOutlet } from "@angular/router";

@Component({
	imports: [RouterOutlet],
	selector: "transsurgeries-root",
	styleUrl: "./app.scss",
	templateUrl: "./app.html",
})
export class RootAppComponent {
	protected readonly title = signal("transsurgeries");
}
