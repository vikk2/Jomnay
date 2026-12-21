sealed class Failure {
  const Failure(this.message);

  // already translated by API when it comes from server
  final String message;
}

// no connection, timeout, or the server is unreachable
final class NetworkFailure extends Failure {
  const NetworkFailure([
    super.message = 'Cannot reach the server. Check your connection.',
  ]);
}

// 401: no token, expired token, or wrong email/pass
final class UnauthorizedFailure extends Failure {
  const UnauthorizedFailure(super.message);
}

// any other error response from API
final class ServerFailure extends Failure {
  const ServerFailure(super.message, {this.statusCode, this.code});

  final int? statusCode; // http status code
  final int? code; // status code (API own status code)
}
