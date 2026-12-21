import { ChangeDetectionStrategy, Component } from '@angular/core';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-users-page',
  templateUrl: './users-page.component.html',
})
export class UsersPageComponent {}
