<template>
  <ion-page>
    <ion-tabs>
      <ion-router-outlet></ion-router-outlet>
      <ion-tab-bar slot="bottom">
        <ion-tab-button tab="launches" href="/tabs/launches">
          <ion-icon aria-hidden="true" :icon="rocketOutline" />
          <ion-label>Launches</ion-label>
        </ion-tab-button>

        <ion-tab-button tab="news" href="/tabs/news">
          <ion-icon aria-hidden="true" :icon="newspaperOutline" />
          <ion-label>News</ion-label>
        </ion-tab-button>

        <ion-tab-button tab="iss" href="/tabs/iss">
          <ion-icon aria-hidden="true" :icon="planetOutline" />
          <ion-label>ISS</ion-label>
        </ion-tab-button>
      </ion-tab-bar>
    </ion-tabs>
  </ion-page>
</template>

<script setup lang="ts">
import { IonTabBar, IonTabButton, IonTabs, IonLabel, IonIcon, IonPage, IonRouterOutlet } from '@ionic/vue';
import { newspaperOutline, planetOutline, rocketOutline } from 'ionicons/icons';
</script>
