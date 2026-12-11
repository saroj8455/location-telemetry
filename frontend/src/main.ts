import { bootstrapApplication } from '@angular/platform-browser';
import { appConfig } from './app/app.config';
import { AppComponent } from './app/app.component';

// Standalone bootstrap (Angular 17 default): no AppModule required.
bootstrapApplication(AppComponent, appConfig).catch((err) => console.error(err));
