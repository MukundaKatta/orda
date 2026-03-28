import { Component, inject } from '@angular/core';
import { MatDialogModule } from '@angular/material/dialog';
import { MatInput } from '@angular/material/input';
import {
  FormControl,
  FormGroup,
  FormsModule,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';
import { MatFormFieldModule } from '@angular/material/form-field';
import { AccountService } from '@orda.features/data-access/services/account/account.service';
import { DialogTemplateComponent } from '@orda.shared/components/dialog/dialog-template.component';
import { Account } from '@orda.core/models/account';
interface CorrectionForm {
  new_balance: FormControl<number | null>;
  reason: FormControl<string>;
}

@Component({
  standalone: true,
  imports: [
    MatDialogModule,
    MatInput,
    MatFormFieldModule,
    FormsModule,
    ReactiveFormsModule,
    DialogTemplateComponent,
  ],
  template: `
    <orda-dialog-template
      [customTemplate]="template"
      [form]="formGroup"
      [title]="'Kontostand korrigieren'"
      (submitClick)="submit()"
      [canSubmit]="formGroup.valid"
    />

    <ng-template #template>
      <mat-dialog-content class="px-1 pt-2">
        <form [formGroup]="formGroup" class="flex flex-col gap-4 min-w-[220px] sm:min-w-[280px]">
          <mat-form-field appearance="outline" class="w-full">
            <mat-label>Neuer Kontostand in €</mat-label>
            
            <input
              matInput
              type="number"
              formControlName="new_balance"
              placeholder="z. B. 12,50"
              min="1"
              max="100"
              step="1"
            />

            @if (formGroup.controls.new_balance.hasError('required')) {
              <mat-error>Betrag ist erforderlich.</mat-error>
            }
            @if (formGroup.controls.new_balance.hasError('min')) {
              <mat-error>Betrag muss größer als 0 sein.</mat-error>
            }
            @if (formGroup.controls.new_balance.hasError('max')) {
              <mat-error>Betrag darf maximal 100 € sein.</mat-error>
            }
          </mat-form-field>

          <mat-form-field appearance="outline" class="w-full">
            <mat-label>Grund</mat-label>
            <input
              matInput
              formControlName="reason"
              placeholder="z. B. Anfangsbestand korrigiert"
              maxlength="120"
            />
            <mat-hint align="end">{{ formGroup.controls.reason.value.length }}/120</mat-hint>

            @if (formGroup.controls.reason.hasError('required')) {
              <mat-error>Bitte einen Grund angeben.</mat-error>
            }
          </mat-form-field>
        </form>
      </mat-dialog-content>
    </ng-template>
  `,
  styleUrl: './account-correction-dialog.component.scss',
})
export class AccountCorrectionDialogComponent extends DialogTemplateComponent<Account> {
  private readonly accountService = inject(AccountService);

  readonly formGroup = new FormGroup<CorrectionForm>({
    new_balance: new FormControl<number | null>(null, {
      validators: [Validators.required, Validators.min(0.01), Validators.max(100)],
    }),
    reason: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
  });

  submit(): void {
    if (this.formGroup.invalid) return;

    const { new_balance, reason } = this.formGroup.getRawValue();

    this.accountService
      .correct(this.inputData.id ?? '', {
        new_balance: Math.round((new_balance ?? 0) * 100),
        reason,
      })
      .subscribe(this.closeObserver);
  }
}