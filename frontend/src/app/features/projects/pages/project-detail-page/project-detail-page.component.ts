import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { forkJoin, finalize } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { ProjectsApiService } from '../../data/projects-api.service';
import type { EligibleMember, Project, ProjectMember, Task } from '../../models/project.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe, RouterLink],
  selector: 'app-project-detail-page',
  styleUrl: './project-detail-page.component.scss',
  templateUrl: './project-detail-page.component.html',
})
export class ProjectDetailPageComponent {
  private readonly api = inject(ProjectsApiService);
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly route = inject(ActivatedRoute);
  private readonly projectId = this.route.snapshot.paramMap.get('projectId');

  protected readonly project = signal<Project | null>(null);
  protected readonly members = signal<ProjectMember[]>([]);
  protected readonly tasks = signal<Task[]>([]);
  protected readonly eligibleMembers = signal<EligibleMember[]>([]);
  protected readonly eligibleMemberCount = signal(0);
  protected readonly totalMembers = signal(0);
  protected readonly memberPage = signal(1);
  protected readonly totalTasks = signal(0);
  protected readonly completedTasks = signal(0);
  protected readonly loading = signal(false);
  protected readonly memberLoading = signal(false);
  protected readonly eligibleLoading = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly memberError = signal<string | null>(null);
  protected readonly eligibleError = signal<string | null>(null);
  protected readonly successMessage = signal<string | null>(null);
  protected readonly selectedUserId = signal('');
  protected readonly eligibleSearch = signal('');
  protected readonly canManage = computed(() => {
    const role = this.auth.currentUser()?.role;
    return role === 'ORGANIZATION_ADMIN' || role === 'PROJECT_MANAGER';
  });
  protected readonly memberPageCount = computed(() => Math.max(1, Math.ceil(this.totalMembers() / 20)));
  protected readonly progress = computed(() =>
    this.totalTasks() === 0 ? 0 : Math.round((this.completedTasks() / this.totalTasks()) * 100),
  );
  protected readonly filteredEligibleMembers = computed(() => {
    const query = this.eligibleSearch().trim().toLocaleLowerCase();
    if (!query) {
      return [];
    }
    return this.eligibleMembers().filter(({ user }) =>
      [user.name, user.email].some((value) => value.toLocaleLowerCase().includes(query)),
    );
  });

  constructor() {
    this.loadProject();
  }

  loadProject(): void {
    if (!this.projectId) {
      this.errorMessage.set('Project identifier is missing.');
      return;
    }
    this.loading.set(true);
    this.errorMessage.set(null);
    forkJoin({
      project: this.api.getProject(this.projectId),
      members: this.api.listMembers(this.projectId, this.memberPage()),
      tasks: this.api.listProjectTasks(this.projectId),
      completed: this.api.getCompletedTaskCount(this.projectId),
    })
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: ({ project, members, tasks, completed }) => {
          this.project.set(project.project);
          this.members.set(members.members);
          this.totalMembers.set(members.total);
          this.tasks.set(tasks.tasks);
          this.totalTasks.set(tasks.total);
          this.completedTasks.set(completed.total);
          if (this.canManage() && project.project.status !== 'ARCHIVED') {
            this.loadEligibleMembers();
          }
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  changeMemberPage(page: number): void {
    if (!this.projectId || page < 1 || page > this.memberPageCount() || page === this.memberPage()) {
      return;
    }
    this.memberLoading.set(true);
    this.memberError.set(null);
    this.api
      .listMembers(this.projectId, page)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.memberLoading.set(false)),
      )
      .subscribe({
        next: (response) => {
          this.members.set(response.members);
          this.totalMembers.set(response.total);
          this.memberPage.set(response.page);
        },
        error: (error: unknown) => this.memberError.set(getApiErrorMessage(error)),
      });
  }

  updateEligibleSearch(event: Event): void {
    if (event.target instanceof HTMLInputElement) {
      this.eligibleSearch.set(event.target.value);
      this.selectedUserId.set('');
    }
  }

  selectMember(member: EligibleMember): void {
    this.selectedUserId.set(member.user.id);
    this.eligibleSearch.set(`${member.user.name} · ${member.user.email}`);
  }

  addMember(): void {
    const userId = this.selectedUserId();
    if (!this.projectId || !userId) {
      return;
    }
    this.memberLoading.set(true);
    this.memberError.set(null);
    this.successMessage.set(null);
    this.api
      .addMember(this.projectId, userId)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.memberLoading.set(false)),
      )
      .subscribe({
        next: () => {
          const chosen = this.eligibleMembers().find((eligible) => eligible.user.id === userId);
          this.successMessage.set(chosen ? `${chosen.user.name} was added to the project.` : 'Project member added.');
          this.selectedUserId.set('');
          this.eligibleSearch.set('');
          this.memberPage.set(1);
          this.loadProject();
        },
        error: (error: unknown) => this.memberError.set(getApiErrorMessage(error)),
      });
  }

  removeMember(member: ProjectMember): void {
    if (!this.projectId || !window.confirm(`Remove ${member.user.name} from this project?`)) {
      return;
    }
    this.memberLoading.set(true);
    this.memberError.set(null);
    this.successMessage.set(null);
    this.api
      .removeMember(this.projectId, member.user.id)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.memberLoading.set(false)),
      )
      .subscribe({
        next: () => {
          this.successMessage.set(`${member.user.name} was removed from the project.`);
          if (this.members().length === 1 && this.memberPage() > 1) {
            this.memberPage.set(this.memberPage() - 1);
          }
          this.loadProject();
        },
        error: (error: unknown) => this.memberError.set(getApiErrorMessage(error)),
      });
  }

  taskStatusLabel(status: Task['status']): string {
    return status.replaceAll('_', ' ').toLowerCase();
  }

  private loadEligibleMembers(): void {
    if (!this.projectId) {
      return;
    }
    this.eligibleLoading.set(true);
    this.eligibleError.set(null);
    this.api
      .listEligibleMembers(this.projectId)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.eligibleLoading.set(false)),
      )
      .subscribe({
        next: (response) => {
          this.eligibleMembers.set(response.users);
          this.eligibleMemberCount.set(response.total);
          if (!response.users.some((candidate) => candidate.user.id === this.selectedUserId())) {
            this.selectedUserId.set('');
          }
        },
        error: (error: unknown) => this.eligibleError.set(getApiErrorMessage(error)),
      });
  }
}
