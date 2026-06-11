import { Component } from '@angular/core';
import { TranslatePipe } from '@ngx-translate/core';
import { RouterLink, RouterLinkActive } from '@angular/router';

@Component({
  selector: 'app-side-bar-menu',
  imports: [TranslatePipe, RouterLink, RouterLinkActive],
  standalone: true,
  template: `
    <div class="glass-card w-full">
      <ul class="flex flex-col gap-2">
        <li
          routerLink="/dashboard"
          routerLinkActive
          #rla0="routerLinkActive"
          [class]="
            'flex items-center gap-2 cursor-pointer p-3 rounded-xl backdrop-blur-[2px] transition-colors duration-200 hover:bg-(--primary-color) ' +
            (rla0.isActive ? 'bg-(--primary-color)' : 'bg-gray-300/30')
          "
        >
          <i class="fa-solid fa-chart-line text-sm"></i>
          <p class="font-bold">{{ 'NAV.DASHBOARD' | translate }}</p>
        </li>
        <li
          routerLink="/devices"
          routerLinkActive
          #rla1="routerLinkActive"
          [class]="
            'flex items-center gap-2 cursor-pointer p-3 rounded-xl backdrop-blur-[2px] transition-colors duration-200 hover:bg-(--primary-color) ' +
            (rla1.isActive ? 'bg-(--primary-color)' : 'bg-gray-300/30')
          "
        >
          <i class="fa-solid fa-hard-drive text-sm"></i>
          <p class="font-bold">{{ 'NAV.DEVICES' | translate }}</p>
        </li>
        <li
          routerLink="/threats"
          routerLinkActive
          #rla2="routerLinkActive"
          [class]="
            'flex items-center gap-2 cursor-pointer p-3 rounded-xl backdrop-blur-[2px] transition-colors duration-200 hover:bg-(--primary-color) ' +
            (rla2.isActive ? 'bg-(--primary-color)' : 'bg-gray-300/30')
          "
        >
          <i class="fa-solid fa-shield-virus text-sm"></i>
          <p class="font-bold">{{ 'NAV.THREATS' | translate }}</p>
        </li>
        <li
          routerLink="/settings"
          routerLinkActive
          #rla3="routerLinkActive"
          [class]="
            'flex items-center gap-2 cursor-pointer p-3 rounded-xl backdrop-blur-[2px] transition-colors duration-200 hover:bg-(--primary-color) ' +
            (rla3.isActive ? 'bg-(--primary-color)' : 'bg-gray-300/30')
          "
        >
          <i class="fa-solid fa-gear text-sm"></i>
          <p class="font-bold">{{ 'NAV.SETTINGS' | translate }}</p>
        </li>
      </ul>
    </div>
  `,
})
export class SideBarMenu {}
