import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:jomnay/core/error/result.dart';
import 'package:jomnay/core/network/api_call.dart';
import 'package:jomnay/core/network/dio_client.dart';

import 'core/config/env.dart';

void main() => runApp(const ProviderScope(child: MaterialApp(home: HealthScreen())));

class HealthScreen extends ConsumerStatefulWidget {
  const HealthScreen({super.key});

  @override
  ConsumerState<HealthScreen> createState() => _HealthScreenState();
}

class _HealthScreenState extends ConsumerState<HealthScreen> {
  final _dio = Dio(BaseOptions(
    baseUrl: Env.apiBaseUrl,
    connectTimeout: const Duration(seconds: 5),
    receiveTimeout: const Duration(seconds: 5),
  ));

  String _result = 'Tap the button';
  bool _loading = false;

  Future<void> _check() async {
  setState(() => _loading = true);
  final result = await safeCall(() => ref.read(dioProvider).get('/auth/me'));
  setState(() {
    _loading = false;
    _result = switch (result) {
      Ok(:final value) => '✅ ${value.data}',
      Err(:final failure) => '❌ ${failure.runtimeType}\n${failure.message}',
    };
  });
}

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Jomnay')),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text('API: ${Env.apiBaseUrl}'),
              const SizedBox(height: 16),
              _loading
                  ? const CircularProgressIndicator()
                  : Text(_result, textAlign: TextAlign.center),
              const SizedBox(height: 16),
              FilledButton(onPressed: _loading ? null : _check, child: const Text('Check API')),
            ],
          ),
        ),
      ),
    );
  }
}