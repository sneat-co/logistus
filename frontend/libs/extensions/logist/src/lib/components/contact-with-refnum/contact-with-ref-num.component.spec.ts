import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ContactWithRefNumComponent } from './contact-with-ref-num.component';

describe('ContactWithRefNumComponent', () => {
  let component: ContactWithRefNumComponent;
  let fixture: ComponentFixture<ContactWithRefNumComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ContactWithRefNumComponent],
      schemas: [CUSTOM_ELEMENTS_SCHEMA],
    })
      .overrideComponent(ContactWithRefNumComponent, {
        set: { imports: [], schemas: [CUSTOM_ELEMENTS_SCHEMA] },
      })
      .compileComponents();

    fixture = TestBed.createComponent(ContactWithRefNumComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
