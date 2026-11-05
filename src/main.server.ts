import type { ApplicationRef } from "@angular/core";
import { BootstrapContext, bootstrapApplication } from "@angular/platform-browser";

import { RootAppComponent } from "./app/app";
import { config } from "./app/app.config.server";

const bootstrap = async (context: BootstrapContext): Promise<ApplicationRef> => bootstrapApplication(RootAppComponent, config, context);

export default bootstrap;
