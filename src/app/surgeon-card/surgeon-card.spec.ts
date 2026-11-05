import { ComponentFixture, TestBed } from "@angular/core/testing";
import { SurgeonCard } from "./surgeon-card";

describe("SurgeonCard", () => {
	let component: SurgeonCard;
	let fixture: ComponentFixture<SurgeonCard>;

	beforeEach(async () => {
		await TestBed.configureTestingModule({
			imports: [SurgeonCard],
		}).compileComponents();

		fixture = TestBed.createComponent(SurgeonCard);
		component = fixture.componentInstance;
		await fixture.whenStable();
	});

	it("should create", () => {
		expect(component).toBeTruthy();
	});
});
