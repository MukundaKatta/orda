import { Component, computed, inject, input } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { rxResource } from '@angular/core/rxjs-interop';
import { MatIcon } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import {
  ProductForDateRange,
  StatisticsService,
} from '@orda.features/data-access/services/statistics.service';

@Component({
  selector: 'orda-top-products',
  imports: [DecimalPipe, MatIcon, MatProgressSpinnerModule],
  templateUrl: './top-products.component.html',
  styleUrl: './top-products.component.scss',
})
export class TopProductsComponent {
  private statisticsService = inject(StatisticsService);

  from = input.required<Date | undefined>();
  to = input.required<Date | undefined>();

  private params = computed(() => ({
    from: this.from(),
    to: this.to(),
  }));

  private productsResource = rxResource({
    params: this.params,
    stream: ({ params }) => this.statisticsService.getProductsForDateRange(params.from, params.to),
    defaultValue: { data: [], from: new Date(), to: new Date() },
  });

  protected loading = computed(() => this.productsResource.isLoading());

  protected topProducts = computed<ProductForDateRange[]>(() => {
    const data = this.productsResource.value()?.data ?? [];
    return [...data].sort((a, b) => b.total_qty - a.total_qty).slice(0, 10);
  });
}
