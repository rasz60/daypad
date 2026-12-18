// 막 발급한 수집 키. 서버는 해시만 남기므로 원문은 발급 응답에서 한 번만 받는다.
// 주소창 · 저장소에 남기지 않고 이 탭이 열려 있는 동안 메모리에만 둔다.
const fresh = new Map<string, string>();

export const rememberKey = (appId: string, key: string): void => {
  fresh.set(appId, key);
};
export const freshKey = (appId: string): string | undefined => fresh.get(appId);
