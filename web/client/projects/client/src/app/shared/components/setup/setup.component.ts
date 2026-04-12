import { Component, inject, signal } from '@angular/core';
import {
  AbstractControl,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  ValidationErrors,
  Validators,
} from '@angular/forms';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatCardModule } from '@angular/material/card';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { SessionService } from '@orda.core/services/session.service';
import { Router } from '@angular/router';

@Component({
  selector: 'orda-setup',
  imports: [
    ReactiveFormsModule,
    MatInputModule,
    MatButtonModule,
    MatFormFieldModule,
    MatCardModule,
    MatProgressSpinnerModule,
  ],
  template: `
    <mat-card class="max-w-5xl mx-auto px-4 py-4 space-y-4">
      <mat-card-header>
        <h2 class="text-3xl font-semibold">Welcome to orda</h2>
      </mat-card-header>
      <mat-card-content>
        <p class="text-center mb-4">Create your admin account to get started.</p>
        <form [formGroup]="setupForm" (submit)="onSubmit()" class="container">
          <mat-form-field appearance="fill">
            <mat-label>Username</mat-label>
            <input
              name="username"
              autocomplete="username"
              matInput
              formControlName="username"
              type="text"
              placeholder="Choose a username"
            />
            @if (setupForm.get('username')?.hasError('required')) {
              <mat-error>Username is required</mat-error>
            } @else if (setupForm.get('username')?.hasError('minlength')) {
              <mat-error>Username must be at least 3 characters</mat-error>
            } @else if (setupForm.get('username')?.hasError('pattern')) {
              <mat-error>Only letters, numbers, hyphens and underscores</mat-error>
            }
          </mat-form-field>

          <mat-form-field appearance="fill">
            <mat-label>Password</mat-label>
            <input
              name="new-password"
              autocomplete="new-password"
              matInput
              formControlName="password"
              type="password"
              placeholder="Choose a password"
            />
            @if (setupForm.get('password')?.hasError('required')) {
              <mat-error>Password is required</mat-error>
            } @else if (setupForm.get('password')?.hasError('minlength')) {
              <mat-error>Password must be at least 6 characters</mat-error>
            }
          </mat-form-field>

          <mat-form-field appearance="fill">
            <mat-label>Confirm Password</mat-label>
            <input
              name="confirm-password"
              autocomplete="new-password"
              matInput
              formControlName="confirmPassword"
              type="password"
              placeholder="Confirm your password"
            />
            @if (setupForm.get('confirmPassword')?.hasError('required')) {
              <mat-error>Please confirm your password</mat-error>
            } @else if (setupForm.get('confirmPassword')?.hasError('passwordMismatch')) {
              <mat-error>Passwords do not match</mat-error>
            }
          </mat-form-field>

          @if (errorMsg() !== '') {
            <mat-error>{{ errorMsg() }}</mat-error>
          }
          <div>
            @if (!isLoading) {
              <button
                mat-flat-button
                color="primary"
                [disabled]="setupForm.invalid"
                type="submit"
              >
                Create Admin Account
              </button>
            } @else {
              <mat-spinner diameter="50" />
            }
          </div>
        </form>
      </mat-card-content>
    </mat-card>
  `,
  host: {
    class: 'flex h-full items-center',
  },
  styles: `
    .container {
      display: flex;
      flex-direction: column;
      justify-content: center;
      align-items: center;
      gap: 0.75rem;
    }

    mat-card {
      height: min-content;
      width: 30rem;
    }

    .mat-mdc-card-header {
      justify-content: center;
    }

    mat-form-field {
      width: 100%;
    }
  `,
})
export class SetupComponent {
  errorMsg = signal('');
  protected isLoading = false;

  protected setupForm = new FormGroup(
    {
      username: new FormControl('', [
        Validators.required,
        Validators.minLength(3),
        Validators.pattern('^[a-zA-Z0-9_-]+$'),
      ]),
      password: new FormControl('', [Validators.required, Validators.minLength(6)]),
      confirmPassword: new FormControl('', [Validators.required]),
    },
    { validators: SetupComponent.passwordMatchValidator },
  );

  private sessionService = inject(SessionService);
  private router = inject(Router);

  private static passwordMatchValidator(control: AbstractControl): ValidationErrors | null {
    const password = control.get('password')?.value;
    const confirmPassword = control.get('confirmPassword')?.value;
    if (password && confirmPassword && password !== confirmPassword) {
      control.get('confirmPassword')?.setErrors({ passwordMismatch: true });
      return { passwordMismatch: true };
    }
    return null;
  }

  onSubmit() {
    this.isLoading = true;
    this.errorMsg.set('');

    if (!this.setupForm.valid) {
      this.isLoading = false;
      return;
    }

    const username = this.setupForm.value.username!;
    const password = this.setupForm.value.password!;

    this.sessionService.completeSetup(username, password).subscribe({
      next: () => {
        this.isLoading = false;
        this.sessionService.needsSetup.set(false);
        this.router.navigate(['/login']).catch(() => undefined);
      },
      error: () => {
        this.isLoading = false;
        this.errorMsg.set('Setup failed. Please try again.');
      },
    });
  }
}
