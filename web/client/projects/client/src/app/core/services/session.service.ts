import { computed, inject, Injectable, signal } from '@angular/core';
import { HOST } from '@orda.core/config/config';
import { HttpClient } from '@angular/common/http';
import { LoginResponse, SessionInfo } from '@orda.core/models/login-response';
import { tap } from 'rxjs';
import { OrdaLogger } from '@orda.shared/services/logger.service';
import { Router } from '@angular/router';

@Injectable({
  providedIn: 'root',
})
export class SessionService {
  private readonly host = inject<string>(HOST);
  private readonly httpClient = inject(HttpClient);
  private readonly logger = inject(OrdaLogger);
  private readonly router = inject(Router);

  user = signal<SessionInfo>({});
  needsSetup = signal(false);

  isAuthenticated = computed(() => !!this.user().username);

  constructor() {
    this.logger.debug('Init SessionService');
    this.checkSetupStatus().subscribe({
      next: (res) => {
        this.needsSetup.set(res.required);
        if (res.required) {
          this.logger.debug('Setup required, redirecting to setup');
          this.router.navigate(['/setup']);
          return;
        }
        if (localStorage.getItem('user')) {
          this.checkSession().subscribe({
            next: (session) => {
              this.user.set(session);
              localStorage.setItem('user', JSON.stringify(session));
              this.logger.debug('SessionService restored');
            },
            error: () => {
              this.logout().subscribe({
                next: () => {
                  this.logger.debug('SessionService logout');
                  this.router.navigate(['/login']);
                },
              });
            },
          });
        }
      },
      error: () => {
        this.logger.debug('Failed to check setup status');
        if (localStorage.getItem('user')) {
          this.checkSession().subscribe({
            next: (session) => {
              this.user.set(session);
              localStorage.setItem('user', JSON.stringify(session));
            },
            error: () => {
              this.logout().subscribe();
            },
          });
        }
      },
    });
  }

  checkSession() {
    const storedUser = localStorage.getItem('user');
    if (storedUser) {
      this.user.set(JSON.parse(storedUser));
    }
    return this.httpClient.get<SessionInfo>(`${this.host}/auth/session`);
  }

  public logout() {
    this.logger.debug('logout');
    localStorage.removeItem('user');
    this.user.set({});
    return this.httpClient.post<void>(`${this.host}/auth/logout`, {}).pipe(
      tap(() => {
        this.logger.debug('logout success');
      }),
    );
  }

  public login(username: string, password: string) {
    this.logger.debug('login');
    return this.httpClient
      .post<LoginResponse<SessionInfo>>(`${this.host}/auth/login`, {
        username,
        password,
      })
      .pipe(
        tap((res) => {
          this.logger.debug('login success');
          this.user.set(res.data);
          localStorage.setItem('user', JSON.stringify(res.data));
        }),
      );
  }

  public hasAdminRole() {
    return this.user().role === 'admin';
  }

  public checkSetupStatus() {
    return this.httpClient.get<{ required: boolean }>(`${this.host}/auth/setup`);
  }

  public completeSetup(username: string, password: string) {
    return this.httpClient.post<{ message: string }>(`${this.host}/auth/setup`, {
      username,
      password,
    });
  }
}
