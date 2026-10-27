import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { SneatAuthStateService } from '@sneat/auth-core';
import { of } from 'rxjs';

import { LogistMenuComponent } from './logist-menu.component';

describe('LogistMenuComponent', () => {
  let component: LogistMenuComponent;
  let fixture: ComponentFixture<LogistMenuComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [LogistMenuComponent],
      providers: [
        {
          provide: SneatAuthStateService,
          useValue: { authState: of({ status: 'notAuthenticated' }) },
        },
      ],
      schemas: [CUSTOM_ELEMENTS_SCHEMA],
    })
      .overrideComponent(LogistMenuComponent, {
        set: { imports: [], providers: [] },
      })
      .compileComponents();

    fixture = TestBed.createComponent(LogistMenuComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    expect(component).toBeTruthy();
    expect(component.authState?.status).toBe('notAuthenticated');
  });
});
