// ---------------------------------------------------------
// COMPONENT 3: Single Deposit Dialog
// ---------------------------------------------------------

import { Component, inject, DestroyRef } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { FormControl, ReactiveFormsModule, FormGroup, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatButtonToggleModule } from '@angular/material/button-toggle';
import { MatDialogModule, MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { DEPOSIT_VALUES } from '@orda.core/constants';
import { Account } from '@orda.core/models/account';
import { AccountService } from '@orda.features/data-access/services/account/account.service';
import { OrdaCurrencyPipe } from '@orda.shared/pipes/currency.pipe';
import { HistoryAction, DepositType } from '../../account.component';
import { map } from 'rxjs/internal/operators/map';

interface DepositForm {
  amountToggle: FormControl<number | null>;
  customAmount: FormControl<number | null>;
  reason: FormControl<string>;
}

@Component({
  standalone: true,
  imports: [
    ReactiveFormsModule,
    MatDialogModule,
    MatFormFieldModule,
    MatInputModule,
    MatButtonModule,
    MatButtonToggleModule,
    OrdaCurrencyPipe,
  ],
  templateUrl: './single-deposit.component.html',
})
export class AccountDepositDialogComponent {
  private readonly accountService = inject(AccountService);
  private readonly dialogRef = inject(MatDialogRef<AccountDepositDialogComponent>);
  private readonly destroyRef = inject(DestroyRef);
  private readonly account = inject<Account>(MAT_DIALOG_DATA);

  protected readonly depositValues = DEPOSIT_VALUES;

  protected readonly form = new FormGroup<DepositForm>({
    amountToggle: new FormControl<number | null>(null, {
      validators: [Validators.required],
    }),
    customAmount: new FormControl<number | null>(null),
    reason: new FormControl('Barzahlung', {
      nonNullable: true,
      validators: [Validators.required],
    }),
  });

  protected readonly isCustomAmount = toSignal(
    this.form.controls.amountToggle.valueChanges.pipe(
      map((value) => value === -1),
      takeUntilDestroyed(this.destroyRef),
    ),
    { initialValue: this.form.controls.amountToggle.value === -1 },
  );

  constructor() {
    this.form.controls.amountToggle.valueChanges
      .pipe(
        takeUntilDestroyed(this.destroyRef),
      )
      .subscribe((value) => {
        const customAmountControl = this.form.controls.customAmount;

        if (value === -1) {
          customAmountControl.setValidators([Validators.required, Validators.min(0.01)]);
        } else {
          customAmountControl.clearValidators();
          customAmountControl.setValue(null, { emitEvent: false });
        }

        customAmountControl.updateValueAndValidity({ emitEvent: false });
      });
  }

  submit(): void {
    if (this.form.invalid) return;

    const { amountToggle, customAmount, reason } = this.form.getRawValue();
    const amountInEuro = amountToggle === -1 ? customAmount : amountToggle;

    if (amountInEuro == null || amountInEuro <= 0) return;

    this.accountService
      .deposit(this.account.id!, {
        amount: Math.round(amountInEuro * 100),
        history_action: HistoryAction.Deposit,
        deposit_type: DepositType.Free,
        reason,
      })
      .subscribe((result) => this.dialogRef.close(result));
  }
}
