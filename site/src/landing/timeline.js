// Every time of the landing animation lives here. `at` and `dur` are in scroll
// seconds; the page is DURATION seconds long. To find a moment, open the dev
// server at /en/?t=6.6, or read the clock in the corner while you scroll.
import gsap from 'gsap';

export const DURATION = 11.5;

export const CAPTION_AT = [0, 1.0, 3.2, 6.4, 7.6, 9.0];

// Green ripples around the dot.
export const PING_AT = { popup: 1.0, after: 9.3 };

export const STEPS = {
  // Sunday: the popup drops from the dot
  popupIn: { at: 1.0, dur: 0.7, ease: 'back.out(1.6)' },
  // The dot turns green when the new analysis is done, white again the week after
  dotGreen: { at: 1.0, dur: 0.4 },
  dotWhite: { at: 9.2, dur: 0.4 },
  // The popup opens into the digest; the desktop steps aside
  windowsOut: { at: 3.0, dur: 0.9, stagger: 0.1, ease: 'power1.in' },
  popupOut: { at: 3.2, dur: 0.4 },
  digestIn: { at: 3.3, dur: 0.8, ease: 'power3.out' },
  rowsIn: { at: 3.7, dur: 0.45, stagger: 0.16, ease: 'power2.out' },
  // One suggestion fits: the rest recede
  othersRecede: { at: 5.3, dur: 0.5 },
  highlight: { at: 5.3, dur: 0.4 },
  fitPill: { at: 5.5, dur: 0.4 },
  // The card opens with the evidence and the skill, and you accept a draft
  digestOut: { at: 6.4, dur: 0.5 },
  detailIn: { at: 6.5, dur: 0.6, ease: 'power3.out' },
  sectionsIn: { at: 6.6, dur: 0.5, stagger: 0.28, ease: 'power2.out' },
  acceptPress: { at: 7.7, dur: 0.15 },
  acceptLabelOut: { at: 7.85, dur: 0.2 },
  accepted: { at: 7.85, dur: 0.3 },
  helpedIn: { at: 7.95, dur: 0.5, ease: 'power2.out' },
  // The week after: the counts, taken again
  detailOut: { at: 9.0, dur: 0.5 },
  afterIn: { at: 9.2, dur: 0.6, ease: 'power3.out' },
  afterItems: { at: 9.3, dur: 0.5, stagger: 0.3, ease: 'power2.out' },
};

// The dot on the dark top bar: white at rest, the ripple's green once analysed.
const DOT_WHITE = '#FFFFFF';
const DOT_GREEN = '#1FB16F';

// Where the popup and the digest grow from, in their own box.
const POPUP_ORIGIN = '301px -17px'; // the tip of its arrow, under the dot
const DIGEST_ORIGIN = '100% 0%'; // its top right corner

// buildTimeline finds the elements by their data-anim name inside root, sets
// how they start, and returns the paused timeline and the idle loops.
export function buildTimeline(root) {
  const all = (name) => [...root.querySelectorAll(`[data-anim="${name}"]`)];
  const one = (name) => root.querySelector(`[data-anim="${name}"]`);

  const captions = all('caption');
  const windows = all('window');
  const popup = one('popup');
  const digest = one('digest');
  const rows = all('suggestion');
  const [, ...others] = rows; // the first one is the one that fits
  const detail = one('detail');
  const sections = all('section');
  const helped = one('helped');
  const accept = one('accept');
  const after = one('after');
  const afterItems = all('after-item');
  const ripple = one('ripple');

  gsap.set(captions, { autoAlpha: 0, y: 20 });
  gsap.set(captions[0], { autoAlpha: 1, y: 0 });
  // Scenes and overlays hide with autoAlpha (opacity plus visibility), so one that
  // is not showing cannot be clicked, or selected in Feega, over the one that is.
  gsap.set(popup, { autoAlpha: 0, transformOrigin: POPUP_ORIGIN, scale: 0.8, y: -10 });
  gsap.set(digest, { autoAlpha: 0, transformOrigin: DIGEST_ORIGIN, scale: 0.5 });
  gsap.set(rows, { opacity: 0, y: 10 });
  gsap.set([one('highlight'), one('fit-pill'), one('accept-done')], { autoAlpha: 0 });
  gsap.set([detail, after], { autoAlpha: 0, y: 10 });
  gsap.set([...sections, helped, ...afterItems], { opacity: 0, y: 12 });
  gsap.set(ripple, { opacity: 0 });

  // Idle life on the desktop, independent of scroll
  const idle = [
    gsap.to(one('caret'), { opacity: 0, duration: 0.5, repeat: -1, yoyo: true, ease: 'steps(1)', repeatDelay: 0.1 }),
    gsap.fromTo(one('pulse'), { scale: 1, opacity: 0.4 }, { scale: 16 / 6, opacity: 0, duration: 1.8, repeat: -1, ease: 'power1.out' }),
  ];

  const tl = gsap.timeline({ defaults: { ease: 'power2.inOut' }, paused: true });
  const step = (name, targets, vars) => {
    const { at, dur, ...rest } = STEPS[name];
    tl.to(targets, { ...vars, ...rest, duration: dur }, at);
  };
  const ping = (at) => tl.fromTo(ripple, { width: 14, height: 14, opacity: 0.9 }, { width: 54, height: 54, opacity: 0, duration: 0.9, ease: 'power1.out', immediateRender: false }, at);

  const dotParts = [one('core'), one('pulse')];
  const dotColor = (name, from, to) => {
    const { at, dur } = STEPS[name];
    tl.fromTo(dotParts, { backgroundColor: from }, { backgroundColor: to, duration: dur, immediateRender: false }, at);
  };

  CAPTION_AT.forEach((at, i) => {
    if (!i) return;
    tl.to(captions[i - 1], { autoAlpha: 0, y: -20, duration: 0.3 }, at - 0.25)
      .fromTo(captions[i], { autoAlpha: 0, y: 20 }, { autoAlpha: 1, y: 0, duration: 0.35 }, at + 0.05);
  });

  step('popupIn', popup, { autoAlpha: 1, scale: 1, y: 0 });
  ping(PING_AT.popup);
  dotColor('dotGreen', DOT_WHITE, DOT_GREEN);

  step('windowsOut', windows, { autoAlpha: 0 });
  step('popupOut', popup, { autoAlpha: 0 });
  step('digestIn', digest, { autoAlpha: 1, scale: 1 });
  step('rowsIn', rows, { opacity: 1, y: 0 });

  step('othersRecede', others, { opacity: 0.25 });
  step('highlight', one('highlight'), { autoAlpha: 1 });
  step('fitPill', one('fit-pill'), { autoAlpha: 1 });

  step('digestOut', digest, { autoAlpha: 0 });
  step('detailIn', detail, { autoAlpha: 1, y: 0 });
  step('sectionsIn', sections, { opacity: 1, y: 0 });
  step('acceptPress', accept, { scale: 0.94, yoyo: true, repeat: 1 });
  step('acceptLabelOut', one('accept-label'), { autoAlpha: 0 });
  step('accepted', one('accept-done'), { autoAlpha: 1 });
  step('accepted', accept, { backgroundColor: '#0B6B45' });
  step('helpedIn', helped, { opacity: 1, y: 0 });

  step('detailOut', detail, { autoAlpha: 0 });
  step('afterIn', after, { autoAlpha: 1, y: 0 });
  step('afterItems', afterItems, { opacity: 1, y: 0 });
  ping(PING_AT.after);
  dotColor('dotWhite', DOT_GREEN, DOT_WHITE);

  // Holds the last frame until DURATION.
  tl.to({}, { duration: 0.01 }, DURATION - 0.01);

  return { tl, idle };
}
