import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { catchError, throwError } from 'rxjs';

// Functional interceptor (Angular 15+): logs every failed HTTP call in one place.
// Later this is where auth headers or a global snackbar would go.
export const httpErrorInterceptor: HttpInterceptorFn = (req, next) =>
  next(req).pipe(
    catchError((err: HttpErrorResponse) => {
      console.error(`[HTTP] ${req.method} ${req.url} failed (${err.status})`, err.message);
      return throwError(() => err);
    }),
  );
