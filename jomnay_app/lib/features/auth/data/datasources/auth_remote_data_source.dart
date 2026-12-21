import 'package:dio/dio.dart';

import '../../../../core/network/api_call.dart';
import '../models/user_model.dart';

class AuthRemoteDataSource {
  const AuthRemoteDataSource(this._dio);
  final Dio _dio;

  /// Returns the access token and the user.
  Future<(String token, UserModel user)> login(
    String email,
    String password,
  ) async {
    final res = await _dio.post(
      '/auth/login',
      data: {'email': email, 'password': password},
    );
    return readData(
      res,
      (json) => (
        json['access_token'] as String,
        UserModel.fromJson(json['user'] as Map<String, dynamic>),
      ),
    );
  }

  Future<UserModel> me() async {
    final res = await _dio.get('/auth/me');
    return readData(
      res,
      (json) => UserModel.fromJson(json as Map<String, dynamic>),
    );
  }
}
