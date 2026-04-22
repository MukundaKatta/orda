import { Component, inject, signal } from '@angular/core';
import { provideNativeDateAdapter } from '@angular/material/core';
import { rxResource } from '@angular/core/rxjs-interop';
import { MatTabsModule } from '@angular/material/tabs';
import { StatisticsService } from '@orda.features/data-access/services/statistics.service';
import { OrdaDayPickerComponent } from '@orda.shared/components/date-pickers/day-picker/day-picker.component';
import { DashboardComponent } from '@orda.features/statistics/dashboard/dashboard.component';
import { ProductsPerViewComponent } from '@orda.features/statistics/day/products-per-view/products-per-view.component';
import { DepositFlowComponent } from '@orda.features/statistics/day/deposit-flow/deposit-flow.component';

@Component({
  selector: 'orda-day',
  imports: [
    OrdaDayPickerComponent,
    DashboardComponent,
    MatTabsModule,
    ProductsPerViewComponent,
    DepositFlowComponent,
  ],
  providers: [provideNativeDateAdapter()],
  template: `
    <orda-day-picker
      [datesAllowed]="transactionDates.value()"
      (fromChange)="from.set($event)"
      [from]="from()"
      (toChange)="to.set($event)"
      [to]="to()"
    />
    <mat-tab-group
      mat-stretch-tabs="false"
      mat-align-tabs="start"
      animationDuration="0ms"
      class="stats-tabs"
    >
      <mat-tab label="Umsatz">
        <ng-template matTabContent>
          <orda-dashboard [msg]="'today'" [from]="from()" [to]="to()" />
        </ng-template>
      </mat-tab>
      <mat-tab label="Produkte pro Ansicht">
        <ng-template matTabContent>
          <orda-products-per-view [from]="from()" [to]="to()" />
        </ng-template>
      </mat-tab>
      <mat-tab label="Pfand">
        <ng-template matTabContent>
          <orda-deposit-flow [from]="from()" [to]="to()" />
        </ng-template>
      </mat-tab>
    </mat-tab-group>
  `,
  styleUrls: ['./day.component.scss'],
})
export class DayComponent {
  statisticsService = inject(StatisticsService);

  current = signal(new Date());
  from = signal(
    new Date(this.current().getFullYear(), this.current().getMonth(), this.current().getDate()),
  );
  to = signal(
    new Date(this.current().getFullYear(), this.current().getMonth(), this.current().getDate() + 1),
  );

  transactionDates = rxResource({
    stream: () => this.statisticsService.getTransactionsDates(),
    defaultValue: [],
  });
}
