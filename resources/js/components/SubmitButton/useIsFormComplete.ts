import { type FormEvent, useCallback, useState } from 'react';

/** Keeps the submit button disabled until every `required` field has a value, as the old forms did. */
export const useIsFormComplete = () => {
    const [isFormComplete, setIsFormComplete] = useState(false);

    const updateFormCompletion = useCallback((event: FormEvent<HTMLFormElement>) => {
        setIsFormComplete(event.currentTarget.checkValidity());
    }, []);

    return { isFormComplete, updateFormCompletion };
};
