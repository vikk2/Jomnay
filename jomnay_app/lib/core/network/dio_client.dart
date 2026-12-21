import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:jomnay/core/config/env.dart';
import 'package:jomnay/core/network/auth_interceptor.dart';
import 'package:jomnay/core/storage/token_storage.dart';
import 'package:jomnay/features/auth/presentation/providers/auth_controller.dart';

// single dio instance for the whole app
final dioProvider = Provider<Dio>((ref) {
  final dio = Dio(
    BaseOptions(
      baseUrl: '${Env.apiBaseUrl}/api/v1',
      connectTimeout: const Duration(seconds: 10),
      receiveTimeout: const Duration(seconds: 10),
      contentType: Headers.jsonContentType,
    ),
  );

  dio.interceptors.add(
    AuthInterceptor(
      ref.read(tokenStorageProvider),
      onUnauthorized: () => ref.read(authControllerProvider.notifier).logout(),
    ),
  );

  if (kDebugMode) {
    dio.interceptors.add(LogInterceptor(requestBody: true, responseBody: true));
  }

  return dio;
});
