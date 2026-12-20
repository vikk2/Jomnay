import 'package:dio/dio.dart';
import 'package:flutter/material.dart';

import 'core/config/env.dart';

void main() => runApp(const MaterialApp(home: HealthScreen()));

class HealthScreen extends StatefulWidget {
  const HealthScreen({super.key});

  @override
  State<HealthScreen> createState() => _HealthScreenState();
}

class _HealthScreenState extends State<HealthScreen> {
  final _dio = Dio(BaseOptions(
    baseUrl: Env.apiBaseUrl,
    connectTimeout: const Duration(seconds: 5),
    receiveTimeout: const Duration(seconds: 5),
  ));

  String _result = 'Tap the button';
  bool _loading = false;

  Future<void> _check() async {
    setState(() => _loading = true);
    try {
      final res = await _dio.get<Map<String, dynamic>>(
        '/health',
        options: Options(headers: {'Accept-Language': 'km'}),
      );
      setState(() => _result = '✅ ${res.statusCode}\n${res.data}');
    } on DioException catch (e) {
      setState(() => _result = '❌ ${e.type}\n${e.message}');
    } finally {
      setState(() => _loading = false);
    }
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