import 'package:jomnay/core/error/failure.dart';

import '../../../../core/error/result.dart';
import '../../../../core/network/api_call.dart';
import '../../../../core/storage/token_storage.dart';
import '../../domain/entities/user.dart';
import '../../domain/repositories/auth_repository.dart';
import '../datasources/auth_remote_data_source.dart';

class AuthRepositoryImpl implements AuthRepository {
  const AuthRepositoryImpl(this._remote, this._tokens);

  final AuthRemoteDataSource _remote;
  final TokenStorage _tokens;

  @override
  Future<Result<User>> login(String email, String password) =>
      safeCall(() async {
        final (token, user) = await _remote.login(email, password);
        await _tokens.save(token);
        return user.toEntity();
      });

  @override
  Future<Result<User>> currentUser() async {
    if (await _tokens.read() == null) {
      return const Err(UnauthorizedFailure('Not logged in'));
    }
    return safeCall(() async => (await _remote.me()).toEntity());
  }

  @override
  Future<void> logout() => _tokens.clear();
}
