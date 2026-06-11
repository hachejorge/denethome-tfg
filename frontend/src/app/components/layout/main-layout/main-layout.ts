import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { TranslatePipe } from '@ngx-translate/core';
import { TooltipHostComponent } from '../../shared/tool-tip/tool-tip-host.component';
import { SideBar } from '../side-bar/side-bar';
import { HeaderMobile } from '../header-mobile/header';

@Component({
  selector: 'app-main-layout',
  standalone: true,
  imports: [TooltipHostComponent, SideBar, RouterOutlet, HeaderMobile],
  template: `
    <div
      class="h-screen w-full bg-[url('assets/images/background3.png')] bg-cover bg-center overflow-hidden"
    >
      <div class="text-white h-full flex flex-col">
        <!-- MOBILE header (oculto en desktop) -->
        <app-header-mobile class="lg:hidden shrink-0" />

        <!-- wrapper que en desktop añade el sidebar -->
        <div class="flex flex-1 min-h-0 lg:p-6 lg:gap-4">
          <div class="hidden lg:block w-64 shrink-0 sticky top-6 h-fit">
            <app-side-bar />
          </div>

          <!-- UN SOLO outlet, con padding diferente según breakpoint -->
          <main class="flex-1 min-h-0 overflow-y-auto p-4 lg:p-0 lg:pr-1">
            <router-outlet />
          </main>
        </div>
      </div>
      <app-tooltip-host />
    </div>
  `,
})
export class MainLayout {}
