import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { OrderRouteCardComponent } from './order-route-card.component';

describe('OrderRouteCardComponent', () => {
  let component: OrderRouteCardComponent;
  let fixture: ComponentFixture<OrderRouteCardComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [OrderRouteCardComponent],
      schemas: [CUSTOM_ELEMENTS_SCHEMA],
    })
      .overrideComponent(OrderRouteCardComponent, {
        set: { imports: [], schemas: [CUSTOM_ELEMENTS_SCHEMA] },
      })
      .compileComponents();

    fixture = TestBed.createComponent(OrderRouteCardComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
