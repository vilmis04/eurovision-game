import { Box, Button, Drawer, Typography } from '@mui/material';
import { useState } from 'react';
import type { Country } from '@/types/game.types';
import { getFlagUrl } from './flag.styles';
import { styles } from './FinalVoteDrawer.styles';
import type { SavePlace } from './voting.types';

interface FinalVoteDrawerProps {
    isOpen: boolean;
    country: Country | null;
    currentPlace: number | null;
    takenPlaces: Set<number>;
    placeCount: number;
    onSave: SavePlace;
    onClose: () => void;
}

export const FinalVoteDrawer = ({
    isOpen,
    country,
    currentPlace,
    takenPlaces,
    placeCount,
    onSave,
    onClose,
}: FinalVoteDrawerProps) => {
    const [selectedPlace, setSelectedPlace] = useState(currentPlace);
    const [wasOpen, setWasOpen] = useState(isOpen);
    // Each opening starts from the country's saved place; the country stays set while the drawer slides away.
    if (isOpen !== wasOpen) {
        setWasOpen(isOpen);
        if (isOpen) {
            setSelectedPlace(currentPlace);
        }
    }
    const places = Array.from({ length: placeCount }, (_, index) => index + 1);

    const togglePlace = (place: number) => setSelectedPlace((selected) => (selected === place ? null : place));

    const savePlace = () => {
        if (country !== null) {
            onSave(country.id, selectedPlace);
        }
        onClose();
    };

    return (
        <Drawer open={isOpen} anchor="bottom" PaperProps={{ sx: styles.container }} onClose={onClose}>
            {country && (
                <Box sx={styles.topBar}>
                    <Box component="img" src={getFlagUrl(country.code)} alt="" sx={styles.flag} />
                    <Box sx={styles.countryInfoWrapper}>
                        <Typography variant="body1" sx={styles.countryName}>
                            {country.name}
                        </Typography>
                        <Typography variant="body1" sx={styles.label}>
                            Select place
                        </Typography>
                    </Box>
                </Box>
            )}
            <Box sx={styles.placeGrid}>
                {places.map((place) => {
                    const isSelected = place === selectedPlace;
                    const isTaken = takenPlaces.has(place);

                    return (
                        <Button
                            key={place}
                            disableRipple
                            variant={isSelected ? 'contained' : 'text'}
                            onClick={() => togglePlace(place)}
                            disabled={isTaken}
                            sx={[
                                isTaken && styles.taken,
                                isSelected && styles.selected,
                                !isSelected && styles.textVariant,
                            ]}
                        >
                            {place}
                        </Button>
                    );
                })}
            </Box>
            <Box sx={styles.buttonContainer}>
                <Button variant="text" sx={[styles.textVariant, styles.cancelButton]} onClick={onClose}>
                    Cancel
                </Button>
                <Button variant="contained" onClick={savePlace}>
                    Save
                </Button>
            </Box>
        </Drawer>
    );
};
