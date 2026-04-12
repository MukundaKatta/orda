import { Routes } from '@angular/router';
import { LoginComponent } from '@orda.shared/components/login/login.component';
import { SetupComponent } from '@orda.shared/components/setup/setup.component';
import { HomeComponent } from '@orda.features/home/home.component';
import { authGuard } from '@orda.core/guards/auth.guard';
import { manageGuard } from '@orda.core/guards/manage.guard';
import { setupGuard } from '@orda.core/guards/setup.guard';

export const routes: Routes = [
  {
    path: 'setup',
    canActivate: [setupGuard],
    loadComponent: () => SetupComponent,
  },
  {
    path: 'login',
    loadComponent: () => LoginComponent,
  },
  {
    path: 'home',
    canActivate: [authGuard],
    loadComponent: () => HomeComponent,
  },
  {
    path: 'manage',
    canActivate: [authGuard, manageGuard],
    loadChildren: () => import('@orda.features/manage/manage.routes'),
  },
  {
    path: 'stats',
    canActivate: [authGuard, manageGuard],
    loadChildren: () => import('@orda.features/statistics/statistic.routes'),
  },
  {
    path: 'order',
    canActivate: [authGuard],
    loadChildren: () => import('@orda.features/order/order.routes'),
  },
  { path: '', redirectTo: 'home', pathMatch: 'full' },
  { path: '**', redirectTo: 'home' },
];
