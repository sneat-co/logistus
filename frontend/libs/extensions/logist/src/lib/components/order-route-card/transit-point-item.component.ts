import { Component, input, model } from '@angular/core';
import {
  IonItemDivider,
  IonItemGroup,
  IonLabel,
} from '@ionic/angular';
import { CountryInputComponent } from '@sneat/components';
import { ITransitPoint } from '../../dto';

@Component({
  selector: 'sneat-transit-point-item',
  templateUrl: './transit-point-item.component.html',
  imports: [IonItemGroup, IonItemDivider, IonLabel, CountryInputComponent],
})
export class TransitPointItemComponent {
  readonly label = input('Transit point');

  readonly transitPoint = model<ITransitPoint>();

  public onCountryChanged(countryID: string): void {
    // console.log('TransitPointItemComponent.onCountryChanged()', countryID);
    if (!this.transitPoint()) {
      return;
    }
    this.transitPoint.update((transitPoint) => ({
      ...transitPoint!,
      countryID,
    }));
  }
}
