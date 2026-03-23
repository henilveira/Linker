abstract final class AppConstants {
  static const appName = 'Linker';
  static const apiBaseUrl = 'https://api.linker.app/v1';
  static const wsBaseUrl = 'wss://ws.linker.app';

  // Auth
  static const accessTokenKey = 'access_token';
  static const refreshTokenKey = 'refresh_token';
  static const userIdKey = 'user_id';
  static const onboardingCompleteKey = 'onboarding_complete';

  // Timeouts
  static const connectionTimeout = Duration(seconds: 10);
  static const receiveTimeout = Duration(seconds: 15);

  // NFC
  static const nfcScanTimeout = Duration(seconds: 30);

  // Sync
  static const syncRetryDelay = Duration(seconds: 5);
  static const maxSyncRetries = 3;
  static const staleEventThreshold = Duration(hours: 1);
}
