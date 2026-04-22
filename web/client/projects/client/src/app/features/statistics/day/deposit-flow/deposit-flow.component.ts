import { Component, computed, inject, input } from '@angular/core';
import { rxResource } from '@angular/core/rxjs-interop';
import { MatIcon } from '@angular/material/icon';
import { MetricCardComponent } from '@orda.shared/components/metric-card/metric-card.component';
import { StatisticsService } from '@orda.features/data-access/services/statistics.service';

@Component({
  selector: 'orda-deposit-flow',
  imports: [MatIcon, MetricCardComponent],
  templateUrl: './deposit-flow.component.html',
  styleUrl: './deposit-flow.component.scss',
})
export class DepositFlowComponent {
  private statisticsService = inject(StatisticsService);

  from = input.required<Date | undefined>();
  to = input.required<Date | undefined>();

  private params = computed(() => ({
    from: this.from(),
    to: this.to(),
  }));

  private resource = rxResource({
    params: this.params,
    stream: ({ params }) => this.statisticsService.getDepositFlow(params.from, params.to),
    defaultValue: { data: null, from: new Date(), to: new Date() },
  });

  protected loading = computed(() => this.resource.isLoading());

  protected flow = computed(() => this.resource.value()?.data ?? null);

  protected hasData = computed(() => {
    const f = this.flow();
    return f !== null && (f.deposit_in !== 0 || f.deposit_out !== 0);
  });
}
