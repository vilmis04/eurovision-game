export type TogglePick = (countryId: number, isPicked: boolean) => void;

export type OpenPlaceDrawer = (countryId: number) => void;

export type SavePlace = (countryId: number, finalPlace: number | null) => void;
