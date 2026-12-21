import 'package:dio/dio.dart';

import '../error/failure.dart';
import '../error/result.dart';

/// Runs an API call and turns any error into a Failure, so callers never need try/catch.
Future<Result<T>> safeCall<T>(Future<T> Function() call) async {
  try {
    return Ok(await call());
  } on DioException catch (e) {
    return Err(_toFailure(e));
  }
}

/// Reads the "data" field of the API envelope {success, message, status_code, data}.
T readData<T>(Response<dynamic> res, T Function(dynamic json) parse) {
  final body = res.data as Map<String, dynamic>;
  return parse(body['data']);
}

Failure _toFailure(DioException e) {
  switch (e.type) {
    case DioExceptionType.connectionTimeout:
    case DioExceptionType.sendTimeout:
    case DioExceptionType.receiveTimeout:
    case DioExceptionType.connectionError:
      return const NetworkFailure();
    default:
      break;
  }

  final res = e.response;
  final body = res?.data;
  final message =
      (body is Map<String, dynamic> ? body['message'] as String? : null) ??
      'Something went wrong, please try again';
  final code = body is Map<String, dynamic>
      ? body['status_code'] as int?
      : null;

  if (res?.statusCode == 401) {
    return UnauthorizedFailure(message);
  }
  return ServerFailure(message, statusCode: res?.statusCode, code: code);
}
