import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { TransitPointItemComponent } from './transit-point-item.component';

describe('TransitPointItemComponent', () => {
  let component: TransitPointItemComponent;
  let fixture: ComponentFixture<TransitPointItemComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [TransitPointItemComponent],
      schemas: [CUSTOM_ELEMENTS_SCHEMA],
    })
      .overrideComponent(TransitPointItemComponent, {
        set: { imports: [], schemas: [CUSTOM_ELEMENTS_SCHEMA] },
      })
      .compileComponents();

    fixture = TestBed.createComponent(TransitPointItemComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
