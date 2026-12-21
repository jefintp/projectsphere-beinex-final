import { ChangeDetectionStrategy, Component } from '@angular/core';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-notifications-page',
  templateUrl: './notifications-page.component.html',
})
export class NotificationsPageComponent {}
