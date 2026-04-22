import { Component, computed, inject, input } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { rxResource } from '@angular/core/rxjs-interop';
import { MatIcon } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatExpansionModule } from '@angular/material/expansion';
import {
  ProductsPerView,
  StatisticsService,
} from '@orda.features/data-access/services/statistics.service';

@Component({
  selector: 'orda-products-per-view',
  imports: [DecimalPipe, MatIcon, MatProgressSpinnerModule, MatExpansionModule],
  templateUrl: './products-per-view.component.html',
  styleUrl: './products-per-view.component.scss',
})
export class ProductsPerViewComponent {
  private statisticsService = inject(StatisticsService);

  from = input.required<Date | undefined>();
  to = input.required<Date | undefined>();

  private params = computed(() => ({
    from: this.from(),
    to: this.to(),
  }));

  private resource = rxResource({
    params: this.params,
    stream: ({ params }) => this.statisticsService.getProductsPerView(params.from, params.to),
    defaultValue: { data: [], from: new Date(), to: new Date() },
  });

  protected loading = computed(() => this.resource.isLoading());

  protected views = computed<ProductsPerView[]>(() => this.resource.value()?.data ?? []);

  protected viewTotal(view: ProductsPerView): number {
    return view.products.reduce((sum, p) => sum + p.total_amount, 0);
  }

  protected viewQty(view: ProductsPerView): number {
    return view.products.reduce((sum, p) => sum + p.total_qty, 0);
  }
}
