import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { catchError, throwError } from 'rxjs';
import { inject } from '@angular/core';
import { Router } from '@angular/router';

export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  const router = inject(Router);

  return next(req).pipe(
    catchError((error) => {
      const httpError = error as HttpErrorResponse;
      console.log('HTTP ERROR', httpError.status, httpError.message);

      // Handle 401 Unauthorized - session expired or invalid
      if (httpError.status === 401) {
        console.log('Session invalid - auto logout');
        // Clear user data from localStorage
        localStorage.removeItem('user');
        // Redirect to login
        router.navigate(['/login']);
      }

      return throwError(() => error);
    }),
  );
};
