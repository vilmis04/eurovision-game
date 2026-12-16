import { Box, Typography } from '@mui/material';
import { memo } from 'react';
import type { Country } from '@/types/game.types';
import { styles } from './CountryRow.styles';
import { FinalVote } from './FinalVote';
import { getFlagUrl } from './flag.styles';
import { SemiVote } from './SemiVote';
import type { OpenPlaceDrawer, TogglePick } from './voting.types';

interface CountryRowProps {
    country: Country;
    isFinal: boolean;
    isPicked: boolean;
    finalPlace: number | null;
    isVotingActive: boolean;
    canPickMore: boolean;
    onTogglePick: TogglePick;
    onOpenPlaceDrawer: OpenPlaceDrawer;
}

export const CountryRow = memo(function CountryRow({
    country: { id, name, code, artist, song },
    isFinal,
    isPicked,
    finalPlace,
    isVotingActive,
    canPickMore,
    onTogglePick,
    onOpenPlaceDrawer,
}: CountryRowProps) {
    const isSelected = isFinal ? finalPlace !== null : isPicked;

    return (
        <Box sx={[styles.container, isSelected && styles.selected]}>
            <Box sx={styles.countryInfo}>
                <Box component="img" src={getFlagUrl(code)} alt="" sx={styles.flag} />
                <Box sx={styles.textWrapper}>
                    <Typography variant="body1" sx={styles.name}>
                        {name}
                    </Typography>
                    <Typography variant="body1" sx={styles.artist}>
                        {artist}
                    </Typography>
                    <Typography variant="body1" sx={styles.song}>
                        {song}
                    </Typography>
                </Box>
            </Box>
            {isFinal ? (
                <FinalVote
                    finalPlace={finalPlace}
                    isVotingActive={isVotingActive}
                    onOpen={() => onOpenPlaceDrawer(id)}
                />
            ) : (
                <SemiVote
                    isPicked={isPicked}
                    isClickable={isVotingActive && (isPicked || canPickMore)}
                    onToggle={() => onTogglePick(id, !isPicked)}
                />
            )}
        </Box>
    );
});
