export type Clock = {
  nowMilliseconds(): number;
};

export const systemClock: Clock = {
  nowMilliseconds: () => Date.now(),
};
