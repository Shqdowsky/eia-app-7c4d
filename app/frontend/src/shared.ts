import constants from '@shared/constants.json';

export type SharedConstants = typeof constants;

export const { events, authCookieName } = constants;
