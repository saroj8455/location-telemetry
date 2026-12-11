import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, throwError } from 'rxjs';

import { API_BASE } from '../config/api.config';
import { AuthService } from '../services/auth.service';

/**
 * Adds "Authorization: Bearer <jwt>" to calls to OUR API only (never leak the
 * token to third-party URLs such as map tiles), and logs out on 401.
 */
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthService);
  const token = auth.token();
  const isApi = req.url.startsWith(API_BASE);

  const authReq = token && isApi ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } }) : req;

  return next(authReq).pipe(
    catchError((err: HttpErrorResponse) => {
      const isAuthCall = req.url.includes('/auth/login') || req.url.includes('/auth/register');
      if (err.status === 401 && isApi && !isAuthCall && token) {
        auth.logout(); // token expired or secret rotated
      }
      return throwError(() => err);
    }),
  );
};
