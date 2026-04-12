import { CanActivateFn, Router } from '@angular/router';
import { inject } from '@angular/core';
import { SessionService } from '@orda.core/services/session.service';

export const authGuard: CanActivateFn = () => {
  const session = inject(SessionService);
  if (session.needsSetup()) {
    return inject(Router).navigate(['/setup']);
  }
  if (session.isAuthenticated()) {
    return true;
  }
  return inject(Router).navigate(['/login']);
};
