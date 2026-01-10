import { bootstrapApplication } from '@angular/platform-browser';
import { appConfig } from './app/app.config';
import { AppComponent123 } from './app/app';

bootstrapApplication(AppComponent123, appConfig)
  .catch((err) => console.error(err));
