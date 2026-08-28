import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { NewOrderContainersFormComponent } from './new-order-containers-form.component';

describe('NewOrderContainersFormComponent', () => {
  let component: NewOrderContainersFormComponent;
  let fixture: ComponentFixture<NewOrderContainersFormComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [NewOrderContainersFormComponent],
      schemas: [CUSTOM_ELEMENTS_SCHEMA],
    })
      .overrideComponent(NewOrderContainersFormComponent, {
        set: { imports: [], schemas: [CUSTOM_ELEMENTS_SCHEMA] },
      })
      .compileComponents();

    fixture = TestBed.createComponent(NewOrderContainersFormComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
